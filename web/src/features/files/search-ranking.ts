export interface RankedSearchResult<Item> {
  item: Item;
  score: number;
  tieBreaker: string;
}

export const pathQueryPrefixPattern = /^(?:[@/]|\.{1,2}(?=\/|$))+/;

export function normalizeSearchQuery(input: string, trimLeadingPattern?: RegExp): string {
  const trimmed = input.trim();
  if (!trimmed) return "";
  const withoutPrefix = trimLeadingPattern ? trimmed.replace(trimLeadingPattern, "") : trimmed;
  return withoutPrefix.toLowerCase();
}

function lengthPenalty(value: string, query: string): number {
  return Math.min(64, Math.max(0, value.length - query.length));
}

export function scoreSubsequenceMatch(value: string, query: string): number | null {
  if (!query) return 0;

  let queryIndex = 0;
  let queryCodePoint = query.codePointAt(0);
  let firstMatchIndex = -1;
  let previousMatchIndex = -1;
  let gapPenalty = 0;

  for (let valueIndex = 0, valueStep = 1; valueIndex < value.length; valueIndex += valueStep) {
    const valueCodePoint = value.codePointAt(valueIndex) ?? 0;
    valueStep = valueCodePoint > 0xffff ? 2 : 1;
    if (valueCodePoint !== queryCodePoint) continue;

    if (firstMatchIndex === -1) firstMatchIndex = valueIndex;
    if (previousMatchIndex !== -1) gapPenalty += valueIndex - previousMatchIndex - 1;

    previousMatchIndex = valueIndex + valueStep - 1;
    queryIndex += valueStep;
    if (queryIndex === query.length) {
      const spanPenalty = previousMatchIndex - firstMatchIndex + 1 - query.length;
      return firstMatchIndex * 2 + gapPenalty * 3 + spanPenalty + lengthPenalty(value, query);
    }
    queryCodePoint = query.codePointAt(queryIndex);
  }

  return null;
}

function findBoundaryMatchIndex(
  value: string,
  query: string,
  boundaryMarkers: readonly string[],
): number | null {
  let bestIndex: number | null = null;
  for (const marker of boundaryMarkers) {
    const index = value.indexOf(`${marker}${query}`);
    if (index === -1) continue;
    const matchIndex = index + marker.length;
    if (bestIndex === null || matchIndex < bestIndex) bestIndex = matchIndex;
  }
  return bestIndex;
}

export interface QueryMatchTiers {
  exactBase: number;
  prefixBase: number;
  boundaryBase: number;
  includesBase: number;
  fuzzyBase: number;
  boundaryMarkers: readonly string[];
}

export function scoreQueryMatch(value: string, query: string, tiers: QueryMatchTiers) {
  if (!value || !query) return null;
  const penalty = lengthPenalty(value, query);
  if (value === query) return tiers.exactBase;
  if (value.startsWith(query)) return tiers.prefixBase + penalty;

  const boundaryIndex = findBoundaryMatchIndex(value, query, tiers.boundaryMarkers);
  if (boundaryIndex !== null) return tiers.boundaryBase + boundaryIndex * 2 + penalty;

  const includesIndex = value.indexOf(query);
  if (includesIndex !== -1) return tiers.includesBase + includesIndex * 2 + penalty;

  const fuzzyScore = scoreSubsequenceMatch(value, query);
  return fuzzyScore === null ? null : tiers.fuzzyBase + fuzzyScore;
}

function compareRankedSearchResults<Item>(
  left: RankedSearchResult<Item>,
  right: RankedSearchResult<Item>,
): number {
  const scoreDelta = left.score - right.score;
  if (scoreDelta !== 0) return scoreDelta;
  return left.tieBreaker.localeCompare(right.tieBreaker);
}

function findInsertionIndex<Item>(
  rankedEntries: readonly RankedSearchResult<Item>[],
  candidate: RankedSearchResult<Item>,
): number {
  let low = 0;
  let high = rankedEntries.length;
  while (low < high) {
    const middle = low + Math.floor((high - low) / 2);
    const current = rankedEntries[middle];
    if (current === undefined) break;
    if (compareRankedSearchResults(candidate, current) < 0) high = middle;
    else low = middle + 1;
  }
  return low;
}

export function insertRankedSearchResult<Item>(
  rankedEntries: RankedSearchResult<Item>[],
  candidate: RankedSearchResult<Item>,
  limit: number,
): void {
  if (limit <= 0) return;
  const insertionIndex = findInsertionIndex(rankedEntries, candidate);
  if (rankedEntries.length < limit) {
    rankedEntries.splice(insertionIndex, 0, candidate);
    return;
  }
  if (insertionIndex >= limit) return;
  rankedEntries.splice(insertionIndex, 0, candidate);
  rankedEntries.pop();
}
