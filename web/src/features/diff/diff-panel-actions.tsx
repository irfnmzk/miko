import {
  ChevronsDownUpIcon,
  ChevronsUpDownIcon,
  Columns2Icon,
  Rows3Icon,
  TextWrapIcon,
} from "lucide-react";

import { Button } from "~/components/ui/button";
import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { RefreshIcon } from "~/components/ui/refresh-icon";
import { Toggle } from "~/components/ui/toggle";
import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";
import { DiffStatLabel } from "~/features/diff/diff-stat-label";
import type { DiffLineStat } from "~/features/diff/diff-rendering";
import {
  setDiffLayout,
  setDiffWordWrap,
  useDiffPanelStore,
  type DiffLayout,
} from "~/state/diff-panel-store";

function isDiffLayout(value: unknown): value is DiffLayout {
  return value === "stacked" || value === "split";
}

export function DiffPanelActions({
  lineStat,
  hasFiles,
  canRefresh,
  refreshing,
  allCollapsed,
  onRefresh,
  onToggleAll,
}: {
  lineStat: DiffLineStat;
  hasFiles: boolean;
  canRefresh: boolean;
  refreshing: boolean;
  allCollapsed: boolean;
  onRefresh: () => void;
  onToggleAll: () => void;
}) {
  const layout = useDiffPanelStore((state) => state.layout);
  const wordWrap = useDiffPanelStore((state) => state.wordWrap);
  const collapseLabel = allCollapsed ? "Expand all files" : "Collapse all files";
  const wrapLabel = wordWrap ? "Disable line wrapping" : "Enable line wrapping";
  return (
    <div className="flex shrink-0 items-center gap-1 [-webkit-app-region:no-drag]">
      {hasFiles ? (
        <DiffStatLabel
          additions={lineStat.additions}
          deletions={lineStat.deletions}
          className="mr-1 text-2xs"
        />
      ) : null}
      {canRefresh ? (
        <LabeledTooltipTrigger
          render={
            <Button
              type="button"
              size="icon-sm"
              variant="ghost"
              aria-label={refreshing ? "Refreshing diff" : "Refresh diff"}
              onClick={onRefresh}
            />
          }
          label={refreshing ? "Refreshing diff…" : "Refresh diff"}
        >
          <RefreshIcon size="sm" refreshing={refreshing} />
        </LabeledTooltipTrigger>
      ) : null}
      {hasFiles ? (
        <LabeledTooltipTrigger
          render={
            <Button
              type="button"
              size="icon-sm"
              variant="ghost"
              aria-label={collapseLabel}
              onClick={onToggleAll}
            />
          }
          label={collapseLabel}
        >
          {allCollapsed ? (
            <ChevronsUpDownIcon className="size-3.5" />
          ) : (
            <ChevronsDownUpIcon className="size-3.5" />
          )}
        </LabeledTooltipTrigger>
      ) : null}
      <ToggleGroup
        aria-label="Diff layout"
        className="shrink-0"
        variant="segmented"
        value={[layout]}
        onValueChange={(value: unknown[]) => {
          const next = value[0];
          if (isDiffLayout(next)) setDiffLayout(next);
        }}
      >
        <ToggleGroupItem aria-label="Stacked diff view" value="stacked">
          <Rows3Icon className="size-3.5" />
        </ToggleGroupItem>
        <ToggleGroupItem aria-label="Split diff view" value="split">
          <Columns2Icon className="size-3.5" />
        </ToggleGroupItem>
      </ToggleGroup>
      <LabeledTooltipTrigger
        render={
          <Toggle
            aria-label={wordWrap ? "Disable diff line wrapping" : "Enable diff line wrapping"}
            variant="ghost"
            size="sm"
            pressed={wordWrap}
            onPressedChange={(pressed) => setDiffWordWrap(pressed)}
          />
        }
        label={wrapLabel}
      >
        <TextWrapIcon className="size-3.5" />
      </LabeledTooltipTrigger>
    </div>
  );
}
