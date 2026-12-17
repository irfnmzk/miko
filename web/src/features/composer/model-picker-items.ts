import type { HarnessCatalog } from "~/api/types";
import { rankModelPickerSearch } from "~/features/composer/model-picker-search";

export interface ModelPickerItem {
  key: string;
  harnessId: string;
  harnessName: string;
  modelId: string;
  name: string;
  creditMultiplier: string;
}

export function modelPickerKey(harnessId: string, modelId: string): string {
  return `${harnessId}\u0000${modelId}`;
}

export function formatCreditMultiplier(multiplier: number): string {
  if (multiplier <= 0) return "";
  return `${Number(multiplier.toFixed(2))}x`;
}

export function buildModelPickerItems(catalogs: readonly HarnessCatalog[]): ModelPickerItem[] {
  return catalogs
    .filter((catalog) => catalog.available)
    .flatMap((catalog) =>
      catalog.models.map((model) => ({
        key: modelPickerKey(catalog.id, model.id),
        harnessId: catalog.id,
        harnessName: catalog.name,
        modelId: model.id,
        name: model.name,
        creditMultiplier: formatCreditMultiplier(model.creditMultiplier),
      })),
    );
}

export function filterModelPickerItems(input: {
  items: readonly ModelPickerItem[];
  query: string;
  selectedHarnessId: string;
  lockedHarnessId: string | null;
}): ModelPickerItem[] {
  const allowed = input.items.filter(
    (item) => input.lockedHarnessId === null || item.harnessId === input.lockedHarnessId,
  );
  if (input.query.trim().length > 0) {
    return rankModelPickerSearch(allowed, input.query, (item) => ({
      name: item.name,
      slug: item.modelId,
      harnessName: item.harnessName,
    }));
  }
  return allowed.filter((item) => item.harnessId === input.selectedHarnessId);
}
