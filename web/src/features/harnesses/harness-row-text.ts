import type { HarnessCatalog } from "~/api/types";

export function harnessRowLine(catalog: HarnessCatalog): string {
  if (!catalog.available) return catalog.problem || "Not set up";
  const count = catalog.models.length;
  return count === 1 ? "1 model" : `${count} models`;
}
