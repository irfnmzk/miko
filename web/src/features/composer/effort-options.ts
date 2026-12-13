import type { KeyboardEvent } from "react";

import type { HarnessModel, HarnessOption } from "~/api/types";
import { type HarnessSelection, selectedChoice } from "~/features/composer/harness-selection";

export const reasoningOptionId = "reasoningEffort";

export function splitEffortOptions(options: readonly HarnessOption[]) {
  const effort = options.find((option) => option.id === reasoningOptionId) ?? null;
  return { effort, others: options.filter((option) => option !== effort) };
}

function isTypeAheadKey(event: KeyboardEvent<HTMLElement>): boolean {
  return (
    event.key.length === 1 &&
    event.key.trim() !== "" &&
    !event.ctrlKey &&
    !event.altKey &&
    !event.metaKey &&
    !event.nativeEvent.isComposing
  );
}

function nextRow(
  rows: HTMLButtonElement[],
  index: number,
  event: KeyboardEvent<HTMLElement>,
): HTMLButtonElement | undefined {
  if (event.key === "ArrowDown" || event.key === "ArrowUp") {
    const step = event.key === "ArrowDown" ? 1 : -1;
    return rows[Math.min(rows.length - 1, Math.max(0, index + step))];
  }
  const wrapped = [...rows.slice(index + 1), ...rows.slice(0, index + 1)];
  return wrapped.find((row) =>
    row.dataset.effortLevel?.toLowerCase().startsWith(event.key.toLowerCase()),
  );
}

export function moveBetweenEffortRows(event: KeyboardEvent<HTMLElement>) {
  const arrow = event.key === "ArrowDown" || event.key === "ArrowUp";
  if (!arrow && !isTypeAheadKey(event)) return;
  if (!(event.target instanceof Node) || !event.currentTarget.contains(event.target)) return;
  const rows = Array.from(
    event.currentTarget.querySelectorAll<HTMLButtonElement>("[data-effort-row]:not(:disabled)"),
  );
  const index = rows.findIndex((row) => row === document.activeElement);
  const next = nextRow(rows, index, event);
  if (!next) return;
  event.preventDefault();
  event.stopPropagation();
  next.focus();
  next.scrollIntoView({ block: "nearest" });
}

export function effortWord(
  model: HarnessModel | null,
  selection: HarnessSelection | null,
): string | null {
  if (model === null) return null;
  const { effort } = splitEffortOptions(model.options);
  if (effort === null) return null;
  return selectedChoice(effort, selection)?.label ?? null;
}
