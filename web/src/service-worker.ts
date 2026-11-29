// Custom service worker (injectManifest): the single offline-intelligence
// layer for the app. The app itself never branches on connectivity — it just
// calls the server, and this worker decides what happens:
//
//   reads             → network-first with a cache fallback (GET /v1/*)
//   idempotent writes → if the network fails, queue in IndexedDB, answer
//                       202, and replay in order on reconnect. Queueable:
//                       - POST /v1/sessions            (deduped by clientId)
//                       - POST .../routine-runs/{id}:checkpoint (run-scoped upsert)
//                       - POST .../routine-runs/{id}:end        (run-scoped upsert)
//   run-state reads   → when offline, GET /v1/routine-runs/{id} is answered
//                       from the queued checkpoint so the runner can restore
//                       mid-set state with no network
//
// iOS note: Safari has no Background Sync, so replays happen when the app is
// next opened/focused — the page pokes us (web/src/lib/api/offline.ts) and we
// replay + broadcast the result. The queue lives in IndexedDB, so it survives
// page and SW restarts.

/// <reference lib="webworker" />
import { clientsClaim } from 'workbox-core';
import { cleanupOutdatedCaches, createHandlerBoundToURL, precacheAndRoute } from 'workbox-precaching';
import { NavigationRoute, registerRoute } from 'workbox-routing';
import { NetworkFirst } from 'workbox-strategies';
import { CacheableResponsePlugin } from 'workbox-cacheable-response';
import { ExpirationPlugin } from 'workbox-expiration';
import {
  queueAdd,
  queueAll,
  queueClear,
  queueDelete,
  queueDeleteWhere,
  type QueuedRequest
} from './lib/api/queue';

declare const self: ServiceWorkerGlobalScope & {
  __WB_MANIFEST: Array<{ url: string; revision?: string }>;
};

// --- App shell ---

// The build pipeline can emit the same URL twice (e.g. manifest.webmanifest
// from the adapter *and* the plugin) with differing auto-revisions, which
// makes workbox throw add-to-cache-list-conflicting-entries at runtime and
// kills the whole precache. Dedupe by URL — last entry wins.
const manifest = new Map<string, { url: string; revision?: string }>();
for (const entry of self.__WB_MANIFEST) manifest.set(entry.url, entry);
precacheAndRoute([...manifest.values()]);
cleanupOutdatedCaches();

// autoUpdate: take over as soon as a new worker is available.
self.addEventListener('install', () => void self.skipWaiting());
clientsClaim();

// SPA navigation fallback: every navigation gets the cached shell — EXCEPT
// server-owned endpoints, which must always reach the network:
//   /v1/*          API routes are never hijacked into returning HTML
//   /oauth/*       OAuth authorization/consent navigations (AI agent flows)
//   /.well-known/* discovery documents
registerRoute(
  new NavigationRoute(createHandlerBoundToURL('/'), {
    denylist: [/^\/v1\//, /^\/oauth\//, /^\/\.well-known\//]
  })
);

// --- API offline strategy ---

function json(body: unknown, status: number): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' }
  });
}

// POSTs that are safe to queue because replaying them is idempotent.
// NEVER queue a non-idempotent write here.
const queueablePosts = [
  /^\/v1\/sessions$/,
  /^\/v1\/supplements\/\d+:intake$/,
  /^\/v1\/routine-runs\/\d+:checkpoint$/,
  /^\/v1\/routine-runs\/\d+:end$/
];

// Run-scoped writes (checkpoint/end) supersede their own queued copy: when a
// fresh one reaches the server directly, older queued copies are stale and
// would overwrite newer state on replay. Sessions are append-only distinct
// rows (unique clientId each) and must never be dropped this way.
const runScopedPost = /:checkpoint$|:end$/;

// Login/logout must pass through untouched, and a successful result clears
// the queue so one account's queued writes are never replayed into another.
registerRoute(
  ({ request, url }) =>
    request.method === 'POST' && /^\/v1\/auth\/(login|logout)$/.test(url.pathname),
  async ({ request }) => {
    const res = await fetch(request);
    if (res.ok) await queueClear();
    return res;
  }
);

// GET /v1/routine-runs/{id} — network first, but when the network is down and
// a checkpoint for that run is queued locally, synthesize the response so the
// runner can resume mid-set state offline ("was I counting, and has the
// timed set already ended?" = now - checkpoint.setStartedAt).
registerRoute(
  ({ request, url }) =>
    request.method === 'GET' && /^\/v1\/routine-runs\/\d+$/.test(url.pathname),
  async ({ request, url }) => {
    try {
      return await fetch(request);
    } catch {
      const runId = url.pathname.split('/').pop() ?? '';
      const queued = await latestQueuedCheckpoint(runId);
      if (!queued) return json({ code: 'UNAVAILABLE', message: 'offline' }, 503);
      return json(
        {
          run: {
            id: runId,
            checkpoint: queued.checkpoint,
            checkpointedAt: new Date(queued.createdAt).toISOString()
          }
        },
        200
      );
    }
  }
);

// Queueable writes: straight through when possible; queue + 202 when not.
registerRoute(
  ({ request, url }) =>
    request.method === 'POST' && queueablePosts.some((re) => re.test(url.pathname)),
  async ({ request, url }) => {
    const body = await request.clone().text();
    try {
      const res = await fetch(request);
      if (res.status >= 500) throw new Error('server error'); // transient — queue
      if (res.ok && runScopedPost.test(url.pathname)) {
        // Fresh state reached the server; drop any stale queued copies.
        await queueDeleteWhere((q) => q.url === url.pathname);
      }
      return res;
    } catch {
      await queueAdd({ url: url.pathname, body, createdAt: Date.now() });
      return json({ queued: true }, 202);
    }
  }
);

// All other GETs: network-first with a 7-day cache fallback (200s only, so a
// 401 still propagates and triggers the page's refresh dance).
registerRoute(
  ({ request, url }) => request.method === 'GET' && url.pathname.startsWith('/v1/'),
  new NetworkFirst({
    cacheName: 'api-v1',
    networkTimeoutSeconds: 3,
    plugins: [
      new CacheableResponsePlugin({ statuses: [200] }),
      new ExpirationPlugin({ maxEntries: 200, maxAgeSeconds: 60 * 60 * 24 * 7 })
    ]
  })
);

// --- Replay ---

async function latestQueuedCheckpoint(runId: string): Promise<{ checkpoint: unknown; createdAt: number } | null> {
  const rows: QueuedRequest[] = await queueAll();
  let best: QueuedRequest | null = null;
  for (const row of rows) {
    if (row.url === `/v1/routine-runs/${runId}:checkpoint`) best = row; // FIFO: last wins
  }
  if (!best) return null;
  try {
    return { checkpoint: JSON.parse(best.body).checkpoint, createdAt: best.createdAt };
  } catch {
    return null;
  }
}

async function flushQueue(): Promise<void> {
  const rows = await queueAll();
  let flushed = 0;
  for (const row of rows) {
    if (row.id === undefined) continue;
    try {
      const res = await fetch(row.url, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: row.body
      });
      if (res.status === 401 || res.status >= 500) {
        // Auth will be refreshed by the page's own calls; retry later, keep order.
        break;
      }
      // 2xx-3xx landed; other 4xx are permanent garbage — drop either way.
      await queueDelete(row.id);
      if (res.ok) flushed++;
    } catch {
      break; // still offline — keep order
    }
  }
  if (flushed > 0) {
    const cs = await self.clients.matchAll();
    for (const c of cs) c.postMessage({ type: 'QUEUE_FLUSHED' });
  }
}

self.addEventListener('message', (event: ExtendableMessageEvent) => {
  if ((event.data as { type?: string } | null)?.type === 'FLUSH_QUEUE') {
    event.waitUntil(flushQueue());
  }
});
