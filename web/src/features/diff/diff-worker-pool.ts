import { WorkerPoolManager } from "@pierre/diffs/worker";
import DiffsWorker from "@pierre/diffs/worker/worker.js?worker";

import { diffThemeName, preferredHighlighter } from "~/features/diff/diff-theme";
import { currentAppearance, subscribeAppearance } from "~/lib/use-appearance";

const idleTimeToLiveMs = 120_000;

interface SharedWorkerPool {
  pool: WorkerPoolManager;
  stopFollowingAppearance: () => void;
  consumers: number;
  idleTimer: ReturnType<typeof setTimeout> | undefined;
}

const shared: { current: SharedWorkerPool | undefined } = { current: undefined };

function workerPoolSize(): number {
  const cores = Math.max(1, navigator.hardwareConcurrency || 4);
  return Math.max(2, Math.min(6, Math.floor(cores / 2)));
}

async function applyAppearanceTheme(pool: WorkerPoolManager) {
  const theme = diffThemeName(currentAppearance());
  const options = pool.getDiffRenderOptions();
  if (options.theme === theme) return;
  await pool.setRenderOptions({ ...options, theme });
}

function followAppearance(pool: WorkerPoolManager): () => void {
  return subscribeAppearance(() => {
    applyAppearanceTheme(pool).catch((error: unknown) => {
      console.error("Could not change the diff theme.", error);
    });
  });
}

function createSharedWorkerPool(): SharedWorkerPool {
  const pool = new WorkerPoolManager(
    {
      workerFactory: () => new DiffsWorker(),
      poolSize: workerPoolSize(),
      totalASTLRUCacheSize: 240,
    },
    {
      theme: diffThemeName(currentAppearance()),
      preferredHighlighter,
      tokenizeMaxLineLength: 1_000,
      useTokenTransformer: true,
    },
  );
  return {
    pool,
    stopFollowingAppearance: followAppearance(pool),
    consumers: 0,
    idleTimer: undefined,
  };
}

function releaseWhenIdle(entry: SharedWorkerPool) {
  entry.consumers -= 1;
  if (entry.consumers !== 0) return;
  entry.idleTimer = setTimeout(() => {
    entry.stopFollowingAppearance();
    entry.pool.terminate();
    if (shared.current === entry) shared.current = undefined;
  }, idleTimeToLiveMs);
}

export function subscribeDiffWorkerPool(onChange: () => void): () => void {
  const entry = shared.current ?? createSharedWorkerPool();
  shared.current = entry;
  clearTimeout(entry.idleTimer);
  entry.idleTimer = undefined;
  entry.consumers += 1;
  onChange();
  return () => releaseWhenIdle(entry);
}

export function currentDiffWorkerPool(): WorkerPoolManager | undefined {
  return shared.current?.pool;
}
