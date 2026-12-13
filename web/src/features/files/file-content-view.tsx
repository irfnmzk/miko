import { EditableFile } from "~/features/files/editable-file";
import { FileLoadingState } from "~/features/files/file-loading-state";
import { FileReadFailure } from "~/features/files/file-read-failure";
import { FileUnavailableState } from "~/features/files/file-unavailable-state";
import type { OpenFile } from "~/features/files/open-file-state";
import type { Appearance } from "~/lib/use-appearance";

export function FileContentView({
  sessionId,
  path,
  file,
  error,
  appearance,
  wordWrap,
  onRetry,
}: {
  sessionId: string;
  path: string;
  file: OpenFile | undefined;
  error: string | null;
  appearance: Appearance;
  wordWrap: boolean;
  onRetry: () => void;
}) {
  if (file === undefined) {
    return error ? <FileReadFailure message={error} onRetry={onRetry} /> : <FileLoadingState />;
  }
  if (!file.editable) return <FileUnavailableState />;
  return (
    <EditableFile
      sessionId={sessionId}
      path={path}
      revision={file.revision}
      contents={file.draft ?? file.content}
      appearance={appearance}
      wordWrap={wordWrap}
    />
  );
}
