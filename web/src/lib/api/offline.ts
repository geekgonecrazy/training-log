// Page-side bridge to the service worker's offline write queue
// (web/src/service-worker.ts, storage in ./queue.ts).
//
// The design rule: the app always calls the server and never branches on
// connectivity — the SW intercepts queueable writes, answers 202 when the
// network is down, and replays them on reconnect. Pages only need this
// module to poke the SW into flushing and to show how much is pending.

import { queueCount } from './queue';

export async function pendingWrites(): Promise<number> {
  return queueCount();
}

export function flushOfflineQueue(): void {
  navigator.serviceWorker?.controller?.postMessage({ type: 'FLUSH_QUEUE' });
}

let setupDone = false;

/** Flush on online/focus; call onFlushed when the SW reports a replay happened. */
export function setupOfflineFlush(onFlushed?: () => void): void {
  if (setupDone || typeof window === 'undefined') return;
  setupDone = true;

  window.addEventListener('online', flushOfflineQueue);
  window.addEventListener('focus', () => {
    if (navigator.onLine) flushOfflineQueue();
  });
  navigator.serviceWorker?.addEventListener('message', (e: MessageEvent) => {
    if ((e.data as { type?: string } | null)?.type === 'QUEUE_FLUSHED') onFlushed?.();
  });
}
