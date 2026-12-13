import { type KeyboardEvent, useMemo, useState } from "react";

import { rankFilePaths } from "~/features/files/file-path-ranking";
import { filePickerMatches } from "~/features/files/file-picker-matches";
import { useFileIndex } from "~/features/files/use-file-index";
import { closeFilePicker } from "~/state/file-picker-store";
import { openFileInPanel } from "~/state/right-panel-store";

function emptyStateMessage(query: string, error: string | null, pending: boolean): string {
  if (error) return error;
  const searching = query.trim().length > 0;
  if (pending) return searching ? "Searching session files…" : "Indexing session files…";
  return searching ? "No matching files." : "No files found.";
}

export function useFilePicker(sessionId: string) {
  const [query, setQuery] = useState("");
  const [highlightedIndex, setHighlightedIndex] = useState(0);
  const index = useFileIndex(sessionId, "picker");
  const matches = useMemo(
    () => filePickerMatches(rankFilePaths(index.paths, query), query),
    [index.paths, query],
  );
  const activeIndex = Math.min(highlightedIndex, Math.max(0, matches.length - 1));

  const open = (path: string) => {
    closeFilePicker();
    openFileInPanel(sessionId, path);
  };

  const changeQuery = (value: string) => {
    setQuery(value);
    setHighlightedIndex(0);
  };

  const handleKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.nativeEvent.isComposing) return;
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      const step = event.key === "ArrowDown" ? 1 : -1;
      const count = matches.length;
      if (count > 0) setHighlightedIndex((activeIndex + step + count) % count);
      return;
    }
    if (event.key !== "Enter") return;
    event.preventDefault();
    const match = matches[activeIndex];
    if (match && !index.pending) open(match.path);
  };

  return {
    query,
    changeQuery,
    matches,
    highlightMatches: /\S/.test(query),
    highlightedIndex: activeIndex,
    setHighlightedIndex,
    open,
    handleKeyDown,
    emptyStateMessage: emptyStateMessage(query, index.error, index.pending),
  };
}
