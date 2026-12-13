import type { SlashCommand } from "~/api/types";
import { fileName, rankFilePaths } from "~/features/files/file-path-ranking";
import {
  insertRankedSearchResult,
  normalizeSearchQuery,
  scoreQueryMatch,
  type RankedSearchResult,
} from "~/features/files/search-ranking";

export type ComposerCommandItem =
  | { id: string; type: "path"; path: string; label: string; description: string }
  | { id: string; type: "slash-command"; name: string; label: string; description: string };

const pathItemLimit = 50;

const commandTiers = {
  exactBase: 0,
  prefixBase: 2,
  boundaryBase: 4,
  includesBase: 6,
  fuzzyBase: 100,
  boundaryMarkers: [" ", "-", "_", ":"],
};

const descriptionTiers = {
  exactBase: 20,
  prefixBase: 22,
  boundaryBase: 24,
  includesBase: 26,
  fuzzyBase: 200,
  boundaryMarkers: [" ", "-", "_"],
};

function parentDirectory(path: string): string {
  return path.slice(0, Math.max(0, path.lastIndexOf("/")));
}

export function pathCommandItems(paths: readonly string[], query: string): ComposerCommandItem[] {
  return rankFilePaths(paths, query, pathItemLimit).map((path) => ({
    id: `path:${path}`,
    type: "path",
    path,
    label: fileName(path).normalize("NFC"),
    description: parentDirectory(path).normalize("NFC"),
  }));
}

function slashCommandScore(command: SlashCommand, query: string): number | null {
  const scores = [
    scoreQueryMatch(command.name.toLowerCase(), query, commandTiers),
    scoreQueryMatch(command.description.toLowerCase(), query, descriptionTiers),
  ].filter((score): score is number => score !== null);
  return scores.length === 0 ? null : Math.min(...scores);
}

export function slashCommandItems(
  commands: readonly SlashCommand[],
  rawQuery: string,
): ComposerCommandItem[] {
  const query = normalizeSearchQuery(rawQuery);
  const ranked: RankedSearchResult<SlashCommand>[] = [];
  for (const command of commands) {
    const score = query ? slashCommandScore(command, query) : 0;
    if (score === null) continue;
    insertRankedSearchResult(ranked, { item: command, score, tieBreaker: command.name }, 100);
  }
  return ranked.map(({ item }) => ({
    id: `slash-command:${item.name}`,
    type: "slash-command",
    name: item.name,
    label: `/${item.name}`,
    description: item.description,
  }));
}

export function composerSuggestionOptionId(listId: string, itemId: string): string {
  return `${listId}-${encodeURIComponent(JSON.stringify(itemId))}`;
}
