// Minimal IndexedDB FIFO for the service worker's offline write queue.
//
// Deliberately dependency-free (no Dexie) so the service-worker bundle stays
// tiny, and shared by both sides: the SW queues and replays requests; pages
// read the count for the "waiting to sync" badge. Don't add page-side writes
// — the SW owns the queue.

export interface QueuedRequest {
  id?: number;
  url: string; // path only, e.g. /v1/sessions
  body: string; // JSON body as sent
  createdAt: number;
}

const DB_NAME = 'api-write-queue';
const STORE = 'requests';
const VERSION = 1;

function open(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, VERSION);
    req.onupgradeneeded = () => {
      const db = req.result;
      if (!db.objectStoreNames.contains(STORE)) {
        db.createObjectStore(STORE, { keyPath: 'id', autoIncrement: true });
      }
    };
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error ?? new Error('open queue failed'));
  });
}

function tx<T>(mode: IDBTransactionMode, run: (store: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  return open().then(
    (db) =>
      new Promise<T>((resolve, reject) => {
        const t = db.transaction(STORE, mode);
        const req = run(t.objectStore(STORE));
        req.onsuccess = () => resolve(req.result);
        req.onerror = () => reject(req.error ?? new Error('queue op failed'));
        t.oncomplete = () => db.close();
      })
  );
}

export function queueAdd(entry: Omit<QueuedRequest, 'id'>): Promise<void> {
  return tx('readwrite', (s) => s.add(entry)).then(() => undefined);
}

/** All queued requests in FIFO (insertion) order. */
export async function queueAll(): Promise<QueuedRequest[]> {
  const rows = await tx('readonly', (s) => s.getAll() as IDBRequest<QueuedRequest[]>);
  return rows.sort((a, b) => (a.id ?? 0) - (b.id ?? 0));
}

export function queueDelete(id: number): Promise<void> {
  return tx('readwrite', (s) => s.delete(id)).then(() => undefined);
}

export function queueClear(): Promise<void> {
  return tx('readwrite', (s) => s.clear()).then(() => undefined);
}

/** Delete every queued request matching pred (used to drop stale run-scoped writes). */
export async function queueDeleteWhere(pred: (q: QueuedRequest) => boolean): Promise<void> {
  for (const row of await queueAll()) {
    if (row.id !== undefined && pred(row)) await queueDelete(row.id);
  }
}

export function queueCount(): Promise<number> {
  return tx('readonly', (s) => s.count());
}
