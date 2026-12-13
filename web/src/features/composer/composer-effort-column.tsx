import type { HarnessModel } from "~/api/types";
import { EffortLevels } from "~/features/composer/effort-levels";
import { moveBetweenEffortRows, splitEffortOptions } from "~/features/composer/effort-options";
import type { HarnessSelection } from "~/features/composer/harness-selection";
import { NoEffortRow } from "~/features/composer/no-effort-row";

function columnHeading(model: HarnessModel | null): string {
  if (model === null) return "Effort";
  const { effort, others } = splitEffortOptions(model.options);
  if (effort) return effort.label;
  return others.length > 0 ? "Options" : "Effort";
}

export function ComposerEffortColumn({
  model,
  selection,
  modelLabel,
  onOptionChange,
}: {
  model: HarnessModel | null;
  selection: HarnessSelection | null;
  modelLabel: string;
  onOptionChange: (optionId: string, choiceId: string) => void;
}) {
  const hasOptions = model !== null && selection !== null && model.options.length > 0;
  return (
    <>
      <div className="shrink-0 px-3 pt-2.5">
        <div className="flex h-8.25 -translate-y-px items-center gap-2 border-b border-border/70 pb-1.5 text-sm">
          <span className="text-muted-foreground">{columnHeading(model)}</span>
          <span className="ms-auto min-w-0 truncate text-muted-foreground text-xs">
            {modelLabel}
          </span>
        </div>
      </div>
      <div
        className="flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto overscroll-contain px-2 pt-2.5 pb-1.5"
        onKeyDownCapture={moveBetweenEffortRows}
      >
        {hasOptions ? (
          <EffortLevels model={model} selection={selection} onOptionChange={onOptionChange} />
        ) : (
          <NoEffortRow />
        )}
      </div>
    </>
  );
}
