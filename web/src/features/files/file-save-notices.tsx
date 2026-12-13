import { Button } from "~/components/ui/button";
import { FileSurfaceNotice } from "~/features/files/file-surface-notice";
import type { OpenFile } from "~/features/files/open-file-state";

export function FileSaveNotices({
  file,
  onReload,
  onOverwrite,
  onRetry,
}: {
  file: OpenFile;
  onReload: () => void;
  onOverwrite: () => void;
  onRetry: () => void;
}) {
  if (file.conflict !== null) {
    return (
      <FileSurfaceNotice
        actions={
          <>
            <Button type="button" size="xs" variant="outline" onClick={onReload}>
              Reload
            </Button>
            <Button type="button" size="xs" variant="outline" onClick={onOverwrite}>
              Overwrite
            </Button>
          </>
        }
      >
        This file changed on disk. Reload to discard your edits, or overwrite it with them.
      </FileSurfaceNotice>
    );
  }
  if (file.saveError !== null) {
    return (
      <FileSurfaceNotice
        actions={
          <Button type="button" size="xs" variant="outline" onClick={onRetry}>
            Try again
          </Button>
        }
      >
        Could not save file. {file.saveError}
      </FileSurfaceNotice>
    );
  }
  return null;
}
