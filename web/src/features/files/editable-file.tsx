import { WorkerPoolContext } from "@pierre/diffs/react";

import { useDiffWorkerPool, useDiffWorkerPoolReady } from "~/features/diff/use-diff-worker-pool";
import { EditableFileSurface } from "~/features/files/editable-file-surface";
import { FileLoadingState } from "~/features/files/file-loading-state";
import type { Appearance } from "~/lib/use-appearance";

export function EditableFile(props: {
  sessionId: string;
  path: string;
  revision: string;
  contents: string;
  appearance: Appearance;
  wordWrap: boolean;
}) {
  const workerPool = useDiffWorkerPool();
  const ready = useDiffWorkerPoolReady(workerPool);
  if (!ready) return <FileLoadingState />;
  return (
    <WorkerPoolContext value={workerPool}>
      <EditableFileSurface
        key={`${props.sessionId}:${props.path}:${props.appearance}`}
        {...props}
      />
    </WorkerPoolContext>
  );
}
