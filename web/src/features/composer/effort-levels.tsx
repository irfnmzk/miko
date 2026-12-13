import type { HarnessModel } from "~/api/types";
import { EffortColumnRow } from "~/features/composer/effort-column-row";
import { splitEffortOptions } from "~/features/composer/effort-options";
import { type HarnessSelection, selectedChoice } from "~/features/composer/harness-selection";
import { OptionMenuRow } from "~/features/composer/option-menu-row";
import { cn } from "~/lib/utils";

export function EffortLevels({
  model,
  selection,
  onOptionChange,
}: {
  model: HarnessModel;
  selection: HarnessSelection;
  onOptionChange: (optionId: string, choiceId: string) => void;
}) {
  const { effort, others } = splitEffortOptions(model.options);
  const effortValue = effort ? (selectedChoice(effort, selection)?.id ?? "") : "";
  const effortShown = effort?.choices.some((choice) => choice.id === effortValue) ?? false;

  return (
    <>
      {effort ? (
        <div role="radiogroup" aria-label={effort.label} className="flex flex-col gap-0.5">
          {effort.choices.map((choice, index) => (
            <EffortColumnRow
              key={choice.id}
              label={choice.label}
              description={choice.description}
              selected={choice.id === effortValue}
              tabStop={effortShown ? choice.id === effortValue : index === 0}
              isDefault={choice.isDefault}
              onPick={() => onOptionChange(effort.id, choice.id)}
            />
          ))}
        </div>
      ) : null}
      {others.length > 0 ? (
        <div
          className={cn("flex flex-col gap-0.5", effort && "mt-1 border-t border-border/70 pt-1")}
        >
          {others.map((option, index) => (
            <OptionMenuRow
              key={option.id}
              option={option}
              value={selectedChoice(option, selection)?.id ?? ""}
              tabStop={!effort && index === 0}
              onChange={(choiceId) => onOptionChange(option.id, choiceId)}
            />
          ))}
        </div>
      ) : null}
    </>
  );
}
