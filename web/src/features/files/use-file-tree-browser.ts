import type { GitStatusEntry } from "@pierre/trees";
import { useFileTree, useFileTreeSearch, useFileTreeSelector } from "@pierre/trees/react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { buildTreeEntries } from "~/features/files/build-tree-entries";
import { fileTreeIcons, treeLoadingIconName } from "~/features/files/file-icons";
import { rankFilePaths, filePickerResultLimit } from "~/features/files/file-path-ranking";
import {
  areAllDirectoriesExpanded,
  setAllDirectoriesExpanded,
} from "~/features/files/file-tree-expansion";
import { fileTreeUnsafeCss } from "~/features/files/file-tree-theme";
import { loadFileAncestors } from "~/features/files/load-file-ancestors";
import { useDirectoryEntries } from "~/features/files/use-directory-entries";
import { useTreeExpansion } from "~/features/files/use-tree-expansion";
import { useTreePathsSync } from "~/features/files/use-tree-paths-sync";
import { useTreeReveal } from "~/features/files/use-tree-reveal";

export interface FileTreeBrowserInput {
  sessionId: string;
  selectedPath: string | null;
  revealId: number;
  changedFiles: readonly GitStatusEntry[];
  indexedPaths: readonly string[];
  refreshKey: number;
  onOpenFile: (path: string) => void;
  onRefresh: () => void;
}

export function useFileTreeBrowser(input: FileTreeBrowserInput) {
  const { sessionId, selectedPath, revealId, changedFiles, indexedPaths, refreshKey } = input;
  const directory = useDirectoryEntries(sessionId);
  const [query, setQuery] = useState("");
  const [expandAll, setExpandAll] = useState(false);
  const trimmedQuery = query.trim();
  const searchMatches = useMemo(
    () => (trimmedQuery ? rankFilePaths(indexedPaths, trimmedQuery) : []),
    [indexedPaths, trimmedQuery],
  );
  const tree = useMemo(
    () => buildTreeEntries(directory.entries, searchMatches),
    [directory.entries, searchMatches],
  );
  const entryKindsRef = useRef(tree.entryKinds);
  const onOpenFileRef = useRef(input.onOpenFile);
  const loadingDirectoriesRef = useRef(directory.loadingDirectories);
  const rebuildingRef = useRef(false);
  const syncingSelectionRef = useRef(false);
  const treeSelectionRef = useRef<string | null>(null);
  const followedRevealRef = useRef<string | null>(null);

  const { model } = useFileTree({
    density: "compact",
    fileTreeSearchMode: "hide-non-matches",
    flattenEmptyDirectories: true,
    initialExpansion: "closed",
    icons: fileTreeIcons,
    paths: [],
    search: false,
    unsafeCSS: fileTreeUnsafeCss,
    onSelectionChange: (selectedPaths) => {
      if (syncingSelectionRef.current) return;
      const path = selectedPaths.at(-1)?.replace(/\/$/, "");
      if (!path || entryKindsRef.current.get(path) !== "file") return;
      treeSelectionRef.current = path;
      onOpenFileRef.current(path);
    },
    renderRowDecoration: ({ item, row }) => {
      const path = item.path.replace(/\/$/, "");
      const open = row.kind === "directory" && row.isExpanded;
      return open && loadingDirectoriesRef.current.has(path)
        ? { icon: treeLoadingIconName, title: "Loading…" }
        : null;
    },
    onSearchChange: (value) => {
      if (value === null && !rebuildingRef.current) setQuery("");
    },
  });

  useEffect(() => {
    entryKindsRef.current = tree.entryKinds;
  }, [tree.entryKinds]);

  const { onOpenFile } = input;
  useEffect(() => {
    onOpenFileRef.current = onOpenFile;
  }, [onOpenFile]);

  useEffect(() => {
    if (loadingDirectoriesRef.current === directory.loadingDirectories) return;
    loadingDirectoriesRef.current = directory.loadingDirectories;
    model.setComposition(model.getComposition());
  }, [directory.loadingDirectories, model]);

  const search = useFileTreeSearch(model);
  const hasNoSearchMatches = search.value.trim().length > 0 && search.matchingPaths.length === 0;
  const allDirectoriesExpanded = useFileTreeSelector(model, (currentModel) =>
    areAllDirectoriesExpanded(currentModel, tree.directoryPaths),
  );
  const collapsesAll = expandAll || allDirectoriesExpanded;

  const stopExpandAll = useCallback(() => setExpandAll(false), []);
  const expandedPathsRef = useTreeExpansion({
    model,
    expansionRoot: sessionId,
    directoryEntries: directory.entries,
    directoryPaths: tree.directoryPaths,
    load: directory.load,
    onCollapse: stopExpandAll,
  });

  useEffect(() => {
    model.setGitStatus(changedFiles);
  }, [changedFiles, model]);

  useEffect(() => {
    const controller = new AbortController();
    if (selectedPath) void loadFileAncestors(selectedPath, directory.load, controller.signal);
    return () => controller.abort();
  }, [directory.load, selectedPath]);

  useTreePathsSync({
    model,
    ready: directory.ready,
    treePaths: tree.treePaths,
    expandedPathsRef,
    followedRevealRef,
    rebuildingRef,
  });

  useEffect(() => {
    if (expandAll && !trimmedQuery) setAllDirectoriesExpanded(model, tree.directoryPaths, true);
  }, [tree.directoryPaths, expandAll, model, trimmedQuery]);

  const clearQuery = useCallback(() => setQuery(""), []);
  useTreeReveal({
    model,
    selectedPath,
    revealId,
    entryKinds: tree.entryKinds,
    treeSelectionRef,
    syncingSelectionRef,
    followedRevealRef,
    onRevealStart: clearQuery,
  });

  const { refresh: refreshDirectories } = directory;
  const refreshTree = useCallback(() => {
    refreshDirectories();
    model.setComposition(model.getComposition());
  }, [refreshDirectories, model]);

  const handledRefreshKey = useRef(refreshKey);
  useEffect(() => {
    if (handledRefreshKey.current === refreshKey) return;
    handledRefreshKey.current = refreshKey;
    refreshTree();
  }, [refreshKey, refreshTree]);

  const toggleAllDirectories = () => {
    const expanded = !collapsesAll;
    setExpandAll(expanded);
    setAllDirectoriesExpanded(model, tree.directoryPaths, expanded);
  };

  const changeQuery = (value: string) => {
    if (value.trim().length === 0) search.close();
    else search.setValue(value);
    setQuery(value);
  };

  const closeSearch = () => {
    setQuery("");
    search.close();
  };

  const stopFollowingReveal = () => {
    followedRevealRef.current = null;
  };

  const reopenSelectedFile = (event: MouseEvent) => {
    if (event.button !== 0) return;
    if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    const selected = model.getSelectedPaths();
    const path = selected.length === 1 ? selected[0] : undefined;
    if (!path || entryKindsRef.current.get(path) !== "file") return;
    const clickedSelectedRow = event
      .composedPath()
      .some((node) => node instanceof HTMLElement && node.getAttribute("data-item-path") === path);
    if (!clickedSelectedRow) return;
    treeSelectionRef.current = path;
    onOpenFileRef.current(path);
  };

  return {
    model,
    query,
    ready: directory.ready,
    isPending: directory.isPending,
    error: directory.error,
    hasEntries: tree.entries.length > 0,
    hasDirectories: tree.directoryPaths.length > 0,
    hasNoSearchMatches,
    searchTruncated: searchMatches.length >= filePickerResultLimit,
    collapsesAll,
    toggleAllDirectories,
    changeQuery,
    closeSearch,
    refresh: input.onRefresh,
    stopFollowingReveal,
    reopenSelectedFile,
  };
}
