import type { WorkerPoolManager } from "@pierre/diffs/worker";
import { useEffect, useState, useSyncExternalStore } from "react";

import { currentDiffWorkerPool, subscribeDiffWorkerPool } from "~/features/diff/diff-worker-pool";

function noPool(): undefined {
  return undefined;
}

export function useDiffWorkerPool(): WorkerPoolManager | undefined {
  return useSyncExternalStore(subscribeDiffWorkerPool, currentDiffWorkerPool, noPool);
}

function poolIsReady(pool: WorkerPoolManager): boolean {
  return pool.isInitialized() || !pool.isWorkingPool();
}

export function useDiffWorkerPoolReady(pool: WorkerPoolManager | undefined): boolean {
  const [readyPool, setReadyPool] = useState<WorkerPoolManager>();
  const ready = pool !== undefined && (readyPool === pool || poolIsReady(pool));

  useEffect(() => {
    let mounted = true;
    const finish = () => {
      if (mounted && pool !== undefined) setReadyPool(pool);
    };
    if (!ready && pool !== undefined) pool.initialize().then(finish, finish);
    return () => {
      mounted = false;
    };
  }, [ready, pool]);

  return ready;
}
