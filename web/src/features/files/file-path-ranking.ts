import {
  insertRankedSearchResult,
  normalizeSearchQuery,
  pathQueryPrefixPattern,
  scoreQueryMatch,
  type RankedSearchResult,
} from "~/features/files/search-ranking";

export const filePickerResultLimit = 200;

const nameTiers = {
  exactBase: 0,
  prefixBase: 1000,
  boundaryBase: 2000,
  includesBase: 3000,
  fuzzyBase: 4000,
  boundaryMarkers: [" ", "-", "_", "."],
};

const pathTiers = {
  exactBase: 0,
  prefixBase: 5000,
  boundaryBase: 6000,
  includesBase: 7000,
  fuzzyBase: 8000,
  boundaryMarkers: ["/", " ", "-", "_", "."],
};

export function fileName(path: string): string {
  return path.slice(path.lastIndexOf("/") + 1);
}

export function normalizedPathQuery(query: string): string {
  return normalizeSearchQuery(query, pathQueryPrefixPattern).replaceAll(/\s/g, "");
}

function filePathScore(path: string, query: string): number | null {
  const nameScore = scoreQueryMatch(fileName(path).toLowerCase(), query, nameTiers);
  const pathScore = scoreQueryMatch(path.toLowerCase(), query, pathTiers);
  if (nameScore === null) return pathScore;
  if (pathScore === null) return nameScore;
  return Math.min(nameScore, pathScore);
}

export function rankFilePaths(
  paths: readonly string[],
  rawQuery: string,
  limit = filePickerResultLimit,
): string[] {
  const query = normalizedPathQuery(rawQuery);
  if (!query) return paths.slice(0, limit);
  const ranked: RankedSearchResult<string>[] = [];
  for (const path of paths) {
    const score = filePathScore(path, query);
    if (score === null) continue;
    insertRankedSearchResult(ranked, { item: path, score, tieBreaker: path }, limit);
  }
  return ranked.map((result) => result.item);
}
