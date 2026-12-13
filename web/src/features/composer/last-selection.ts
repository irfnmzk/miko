import type { HarnessSelection } from "~/features/composer/harness-selection";

const storageKey = "miko:composer-selection";

function isStringRecord(value: unknown): value is Record<string, string> {
  if (typeof value !== "object" || value === null) return false;
  return Object.values(value).every((entry) => typeof entry === "string");
}

function isSelection(value: unknown): value is HarnessSelection {
  if (typeof value !== "object" || value === null) return false;
  const record: Record<string, unknown> = { ...value };
  return (
    typeof record.harness === "string" &&
    typeof record.model === "string" &&
    isStringRecord(record.modelOptions)
  );
}

export function readLastSelection(storage: Storage): HarnessSelection | null {
  try {
    const stored: unknown = JSON.parse(storage.getItem(storageKey) ?? "null");
    return isSelection(stored) ? stored : null;
  } catch {
    return null;
  }
}

export function rememberSelection(storage: Storage, selection: HarnessSelection): void {
  try {
    storage.setItem(storageKey, JSON.stringify(selection));
  } catch (error) {
    console.error("Could not remember the model selection.", error);
  }
}
