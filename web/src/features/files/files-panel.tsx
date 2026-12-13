import type { Item, Session } from "~/api/types";
import { FileBrowserPanel } from "~/features/files/file-browser-panel";
import { FileContentView } from "~/features/files/file-content-view";
import { FileExplorerPane } from "~/features/files/file-explorer-pane";
import { FileSaveNotices } from "~/features/files/file-save-notices";
import { OpenFileHeader } from "~/features/files/open-file-header";
import { useFilesPanel } from "~/features/files/use-files-panel";
import { useAppearance } from "~/lib/use-appearance";
import { cn } from "~/lib/utils";

export function FilesPanel({
  session,
  items,
  rootLabel,
}: {
  session: Session;
  items: readonly Item[];
  rootLabel: string;
}) {
  const panel = useFilesPanel(session, items);
  const appearance = useAppearance();
  const { path, file } = panel;

  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden bg-background" data-files-panel>
      {path ? (
        <OpenFileHeader
          rootLabel={rootLabel}
          path={path}
          showsText={file?.editable === true}
          wordWrap={panel.wordWrap}
          explorerOpen={panel.explorerOpen}
          onToggleWordWrap={panel.toggleWordWrap}
          onToggleExplorer={panel.toggleExplorer}
        />
      ) : null}
      {path && file ? (
        <FileSaveNotices
          file={file}
          onReload={panel.reloadFromDisk}
          onOverwrite={panel.overwriteOnDisk}
          onRetry={panel.retrySave}
        />
      ) : null}
      <div className="flex min-h-0 flex-1 overflow-hidden">
        <div className={cn("min-w-0 flex-1 flex-col overflow-hidden", path ? "flex" : "hidden")}>
          {path ? (
            <FileContentView
              sessionId={session.id}
              path={path}
              file={file}
              error={panel.readError}
              appearance={appearance}
              wordWrap={panel.wordWrap}
              onRetry={panel.retryRead}
            />
          ) : null}
        </div>
        {panel.showExplorer ? (
          <FileExplorerPane besideFile={path !== null}>
            <FileBrowserPanel
              key={session.id}
              sessionId={session.id}
              selectedPath={path}
              revealId={panel.revealId}
              changedFiles={panel.changedFiles}
              indexedPaths={panel.indexedPaths}
              refreshKey={panel.refreshKey}
              onOpenFile={panel.openFile}
              onRefresh={panel.refresh}
            />
          </FileExplorerPane>
        ) : null}
      </div>
    </div>
  );
}
