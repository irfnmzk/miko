import { normalizeSearchQuery, scoreSubsequenceMatch } from "~/features/files/search-ranking";

export interface ModelPickerSearchableModel {
  name: string;
  slug: string;
  harnessName: string;
}

const exactNameScore = -1000;
const boundaryMarkers = [" ", "-", "_", "/"];

function normalizeModelSearchText(value: string): string {
  return normalizeSearchQuery(value).normalize("NFC");
}

function startsAtBoundary(value: string, token: string): boolean {
  return boundaryMarkers.some((marker) => value.includes(`${marker}${token}`));
}

function scoreToken(field: string, token: string, fieldBase: number): number | null {
  if (field === token) return fieldBase;
  if (field.startsWith(token)) return fieldBase + 2;
  if (startsAtBoundary(field, token)) return fieldBase + 4;
  if (field.includes(token)) return fieldBase + 6;
  if (token.length < 3) return null;
  const fuzzy = scoreSubsequenceMatch(field, token);
  return fuzzy === null ? null : fieldBase + 100 + fuzzy;
}

function searchFields(model: ModelPickerSearchableModel): Array<readonly [string, number]> {
  const combined = [model.name, model.harnessName].join(" ");
  return [model.name, model.harnessName, combined, model.slug].flatMap((value, index) =>
    value ? [[normalizeModelSearchText(value), index * 10] as const] : [],
  );
}

function normalizedTokens(query: string): string[] {
  return normalizeModelSearchText(query)
    .split(/\s+/u)
    .filter((token) => token.length > 0);
}

export function scoreModelPickerSearch(
  model: ModelPickerSearchableModel,
  query: string,
): number | null {
  const tokens = normalizedTokens(query);
  if (tokens.length === 0) return 0;
  if (tokens.join(" ") === normalizeModelSearchText(model.name).replace(/\s+/gu, " ")) {
    return exactNameScore;
  }
  const fields = searchFields(model);
  let score = 0;
  for (const token of tokens) {
    const tokenScores = fields.flatMap(([field, base]) => {
      const tokenScore = scoreToken(field, token, base);
      return tokenScore === null ? [] : [tokenScore];
    });
    if (tokenScores.length === 0) return null;
    score += Math.min(...tokenScores);
  }
  return score;
}

export function rankModelPickerSearch<Item>(
  items: readonly Item[],
  query: string,
  toSearchable: (item: Item) => ModelPickerSearchableModel,
): Item[] {
  const ranked: Array<{ item: Item; score: number; order: number }> = [];
  items.forEach((item, order) => {
    const score = scoreModelPickerSearch(toSearchable(item), query);
    if (score !== null) ranked.push({ item, score, order });
  });
  return ranked
    .toSorted((left, right) => left.score - right.score || left.order - right.order)
    .map((entry) => entry.item);
}
