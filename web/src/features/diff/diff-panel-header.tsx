import type { DiffScope } from "~/api/types";
import { DiffBranch } from "~/api/types";
import { DiffComparisonRefs } from "~/features/diff/diff-comparison-refs";
import { DiffPanelActions } from "~/features/diff/diff-panel-actions";
import type { DiffLineStat } from "~/features/diff/diff-rendering";
import { DiffScopeMenu } from "~/features/diff/diff-scope-menu";

export function DiffPanelHeader({
  scope,
  headRef,
  baseRef,
  lineStat,
  hasFiles,
  canRefresh,
  refreshing,
  allCollapsed,
  onSelectScope,
  onRefresh,
  onToggleAll,
}: {
  scope: DiffScope;
  headRef: string;
  baseRef: string;
  lineStat: DiffLineStat;
  hasFiles: boolean;
  canRefresh: boolean;
  refreshing: boolean;
  allCollapsed: boolean;
  onSelectScope: (scope: DiffScope) => void;
  onRefresh: () => void;
  onToggleAll: () => void;
}) {
  const showRefs = scope === DiffBranch && baseRef !== "";
  return (
    <>
      <div className="@container/diff-refs flex min-w-0 flex-1 items-center gap-3 [-webkit-app-region:no-drag]">
        <DiffScopeMenu scope={scope} onSelect={onSelectScope} />
        {showRefs ? <DiffComparisonRefs headRef={headRef} baseRef={baseRef} /> : null}
      </div>
      <DiffPanelActions
        lineStat={lineStat}
        hasFiles={hasFiles}
        canRefresh={canRefresh}
        refreshing={refreshing}
        allCollapsed={allCollapsed}
        onRefresh={onRefresh}
        onToggleAll={onToggleAll}
      />
    </>
  );
}
