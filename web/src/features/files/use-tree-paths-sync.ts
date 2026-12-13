import type { FileTree } from "@pierre/trees";
import { type RefObject, useEffect, useRef } from "react";

import {
  buildFileTreePathUpdates,
  shouldRebuildFileTree,
} from "~/features/files/file-tree-path-updates";

interface TreePathsSyncInput {
  model: FileTree;
  ready: boolean;
  treePaths: readonly string[];
  expandedPathsRef: RefObject<Set<string>>;
  followedRevealRef: RefObject<string | null>;
  rebuildingRef: RefObject<boolean>;
}

function rebuildTree(model: FileTree, treePaths: readonly string[], expandedPaths: Set<string>) {
  const activeSearch = model.isSearchOpen() ? model.getSearchValue() : null;
  if (activeSearch !== null) model.closeSearch();
  model.resetPaths(treePaths, { initialExpandedPaths: [...expandedPaths] });
  if (activeSearch !== null) model.setSearch(activeSearch);
}

export function useTreePathsSync({
  model,
  ready,
  treePaths,
  expandedPathsRef,
  followedRevealRef,
  rebuildingRef,
}: TreePathsSyncInput) {
  const previousTreePathsRef = useRef<readonly string[] | null>(null);

  useEffect(() => {
    if (!ready || previousTreePathsRef.current === treePaths) return;
    const previousTreePaths = previousTreePathsRef.current;
    previousTreePathsRef.current = treePaths;
    if (previousTreePaths === null) {
      model.resetPaths(treePaths);
      return;
    }
    const updates = buildFileTreePathUpdates(previousTreePaths, treePaths);
    if (shouldRebuildFileTree(previousTreePaths, treePaths, updates)) {
      rebuildingRef.current = true;
      rebuildTree(model, treePaths, expandedPathsRef.current);
      rebuildingRef.current = false;
    } else if (updates.length > 0) {
      model.batch(updates);
    } else {
      return;
    }
    if (followedRevealRef.current !== null) {
      model.scrollToPath(followedRevealRef.current, { focus: false, offset: "center" });
    }
  }, [ready, model, treePaths, expandedPathsRef, followedRevealRef, rebuildingRef]);
}
