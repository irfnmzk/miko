import type { Item, Session } from "~/api/types";
import { DiffFilesView } from "~/features/diff/diff-files-view";
import { DiffPanelHeader } from "~/features/diff/diff-panel-header";
import { DiffPanelLoadingState } from "~/features/diff/diff-panel-loading-state";
import { DiffPanelMessage } from "~/features/diff/diff-panel-message";
import { DiffPanelNotice } from "~/features/diff/diff-panel-notice";
import { DiffPanelShell } from "~/features/diff/diff-panel-shell";
import { diffPanelView } from "~/features/diff/diff-panel-view";
import { DiffRawPatch } from "~/features/diff/diff-raw-patch";
import { diffScopeLoadingLabel } from "~/features/diff/diff-scope";
import { useDiffPanel } from "~/features/diff/use-diff-panel";
import { selectDiffScope, useDiffPanelStore } from "~/state/diff-panel-store";
import { openFileInPanel } from "~/state/right-panel-store";

export function DiffPanel({ session, items }: { session: Session; items: readonly Item[] }) {
  const panel = useDiffPanel(session, items);
  const wordWrap = useDiffPanelStore((state) => state.wordWrap);
  const { diff, error, pending, refresh } = panel.sessionDiff;
  const view = diffPanelView(diff, error, panel.renderable);
  const loadingLabel = diffScopeLoadingLabel(panel.scope);

  const header = (
    <DiffPanelHeader
      scope={panel.scope}
      headRef={session.branch || "HEAD"}
      baseRef={diff?.baseRef ?? ""}
      lineStat={panel.lineStat}
      hasFiles={panel.entries.length > 0}
      canRefresh={diff?.isRepository !== false}
      refreshing={pending}
      allCollapsed={panel.allCollapsed}
      onSelectScope={(scope) => selectDiffScope(session.id, scope)}
      onRefresh={refresh}
      onToggleAll={() => panel.collapse.toggleAll(panel.fileKeys)}
    />
  );

  return (
    <DiffPanelShell header={header}>
      <div className="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden bg-background">
        {diff?.truncated ? (
          <DiffPanelNotice>
            This preview exceeds the size limit. Changes shown are incomplete.
          </DiffPanelNotice>
        ) : null}
        {error !== null && diff !== null ? (
          <div className="px-3 pt-2">
            <p className="mb-2 text-2xs text-error/80">{error}</p>
          </div>
        ) : null}
        {view.kind === "loading" ? <DiffPanelLoadingState label={loadingLabel} /> : null}
        {view.kind === "error" ? (
          <div className="px-3 pt-2">
            <p className="mb-2 text-2xs text-error/80">{view.message}</p>
          </div>
        ) : null}
        {view.kind === "not-repository" ? (
          <DiffPanelMessage>
            Diffs are unavailable because this session folder is not a git repository.
          </DiffPanelMessage>
        ) : null}
        {view.kind === "no-changes" ? (
          <DiffPanelMessage>No net changes in this selection.</DiffPanelMessage>
        ) : null}
        {view.kind === "no-patch" ? (
          <DiffPanelMessage>No patch available for this selection.</DiffPanelMessage>
        ) : null}
        {view.kind === "raw" ? (
          <DiffRawPatch text={view.text} reason={view.reason} wordWrap={wordWrap} />
        ) : null}
        {view.kind === "files" ? (
          <DiffFilesView
            items={panel.codeViewItems}
            loadingLabel={loadingLabel}
            fileReveal={panel.fileReveal}
            onToggleFile={panel.collapse.toggle}
            onOpenFile={(filePath) => openFileInPanel(session.id, filePath)}
            onFileCollapsedChange={panel.collapse.setCollapsed}
          />
        ) : null}
      </div>
    </DiffPanelShell>
  );
}
