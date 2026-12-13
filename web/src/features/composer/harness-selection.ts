import type {
  HarnessCatalog,
  HarnessChoice,
  HarnessModel,
  HarnessOption,
  SelectionRequest,
} from "~/api/types";

export type HarnessSelection = SelectionRequest;

export function findHarness(catalogs: readonly HarnessCatalog[], harnessId: string) {
  return catalogs.find((catalog) => catalog.id === harnessId) ?? null;
}

export function findModel(
  catalogs: readonly HarnessCatalog[],
  harnessId: string,
  modelId: string,
): HarnessModel | null {
  return findHarness(catalogs, harnessId)?.models.find((model) => model.id === modelId) ?? null;
}

function defaultModel(catalog: HarnessCatalog): HarnessModel | null {
  return catalog.models.find((model) => model.isDefault) ?? catalog.models[0] ?? null;
}

export function defaultChoice(option: HarnessOption): HarnessChoice | null {
  return option.choices.find((choice) => choice.isDefault) ?? null;
}

export function resolveModelOptions(
  model: HarnessModel,
  current: Readonly<Record<string, string>>,
): Record<string, string> {
  const resolved: Record<string, string> = {};
  for (const option of model.options) {
    const kept = option.choices.find((choice) => choice.id === current[option.id]);
    const choice = kept ?? defaultChoice(option);
    if (choice) resolved[option.id] = choice.id;
  }
  return resolved;
}

function selectionFor(
  catalog: HarnessCatalog,
  model: HarnessModel,
  options: Readonly<Record<string, string>>,
): HarnessSelection {
  return {
    harness: catalog.id,
    model: model.id,
    modelOptions: resolveModelOptions(model, options),
  };
}

function harnessDefault(catalog: HarnessCatalog): HarnessSelection | null {
  const model = defaultModel(catalog);
  return model ? selectionFor(catalog, model, {}) : null;
}

export function defaultSelection(catalogs: readonly HarnessCatalog[]): HarnessSelection | null {
  const preferred = catalogs.find((catalog) => catalog.available) ?? catalogs[0];
  return preferred ? harnessDefault(preferred) : null;
}

export function resolveSelection(
  catalogs: readonly HarnessCatalog[],
  preferred: HarnessSelection | null,
): HarnessSelection | null {
  if (preferred === null) return defaultSelection(catalogs);
  const catalog = findHarness(catalogs, preferred.harness);
  if (catalog === null) return defaultSelection(catalogs);
  const model = catalog.models.find((candidate) => candidate.id === preferred.model);
  if (!model) return harnessDefault(catalog) ?? preferred;
  return selectionFor(catalog, model, preferred.modelOptions);
}

export function withModel(
  catalogs: readonly HarnessCatalog[],
  current: HarnessSelection | null,
  harnessId: string,
  modelId: string,
): HarnessSelection {
  const model = findModel(catalogs, harnessId, modelId);
  const options = current?.modelOptions ?? {};
  if (model === null) return { harness: harnessId, model: modelId, modelOptions: {} };
  return { harness: harnessId, model: modelId, modelOptions: resolveModelOptions(model, options) };
}

export function withOption(
  selection: HarnessSelection,
  optionId: string,
  choiceId: string,
): HarnessSelection {
  return { ...selection, modelOptions: { ...selection.modelOptions, [optionId]: choiceId } };
}

export function selectedChoice(
  option: HarnessOption,
  selection: HarnessSelection | null,
): HarnessChoice | null {
  const chosen = option.choices.find((choice) => choice.id === selection?.modelOptions[option.id]);
  return chosen ?? defaultChoice(option);
}

export function sameSelection(left: HarnessSelection, right: HarnessSelection): boolean {
  if (left.harness !== right.harness || left.model !== right.model) return false;
  const leftKeys = Object.keys(left.modelOptions);
  if (leftKeys.length !== Object.keys(right.modelOptions).length) return false;
  return leftKeys.every((key) => left.modelOptions[key] === right.modelOptions[key]);
}
