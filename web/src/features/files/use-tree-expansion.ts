import type { FileTree, FileTreeDirectoryHandle, FileTreeItemHandle } from "@pierre/trees";
import { useEffect, useEffectEvent, useRef, useState } from "react";

import {
  coalesceReentrantCalls,
  onlyChildren,
  readExpandedDirectories,
  writeExpandedDirectories,
} from "~/features/files/file-tree-expansion";
import { treePath, type TreeEntry } from "~/features/files/tree-entry";

const maxFoldersOpenedWithParent = 16;

interface TreeExpansionInput {
  model: FileTree;
  expansionRoot: string;
  directoryEntries: readonly TreeEntry[];
  directoryPaths: readonly string[];
  load: (directoryPath: string) => Promise<void>;
  onCollapse: () => void;
}

function asDirectory(item: FileTreeItemHandle | null): FileTreeDirectoryHandle | null {
  return item !== null && "expand" in item ? item : null;
}

function openOnlyChild(
  model: FileTree,
  openingPaths: Map<string, number>,
  childrenByParent: ReadonlyMap<string, TreeEntry | null>,
  path: string,
) {
  const remaining = openingPaths.get(path);
  if (remaining === undefined) return;
  const child = childrenByParent.get(path.replace(/\/$/, ""));
  if (child === undefined) return;
  if (child?.kind !== "directory" || remaining === 0) {
    openingPaths.delete(path);
    return;
  }
  const childItem = asDirectory(model.getItem(treePath(child)));
  if (childItem === null) return;
  openingPaths.delete(path);
  if (childItem.isExpanded()) return;
  openingPaths.set(treePath(child), remaining - 1);
  childItem.expand();
}

export function useTreeExpansion({
  model,
  expansionRoot,
  directoryEntries,
  directoryPaths,
  load,
  onCollapse,
}: TreeExpansionInput) {
  const expandedPathsRef = useRef(new Set<string>());
  const openingPathsRef = useRef(new Map<string, number>());
  const handleCollapse = useEffectEvent(onCollapse);
  const [pendingExpandedPaths] = useState(
    () => new Set(readExpandedDirectories(window.localStorage, expansionRoot)),
  );

  useEffect(() => {
    const currentPaths = new Set(directoryPaths);
    for (const path of expandedPathsRef.current) {
      if (!currentPaths.has(path)) expandedPathsRef.current.delete(path);
    }
    for (const path of openingPathsRef.current.keys()) {
      if (!currentPaths.has(path)) openingPathsRef.current.delete(path);
    }
    const childrenByParent = onlyChildren(directoryEntries);
    const loadExpanded = coalesceReentrantCalls(() => {
      if (model.isSearchOpen()) return;
      let changed = false;
      for (const path of directoryPaths) {
        const directory = asDirectory(model.getItem(path));
        const restored = directory !== null && pendingExpandedPaths.delete(path);
        if (restored) directory.expand();
        if (directory?.isExpanded()) {
          if (!expandedPathsRef.current.has(path)) {
            expandedPathsRef.current.add(path);
            changed = true;
            if (!restored && !openingPathsRef.current.has(path)) {
              openingPathsRef.current.set(path, maxFoldersOpenedWithParent);
            }
            void load(path.replace(/\/$/, ""));
          }
          openOnlyChild(model, openingPathsRef.current, childrenByParent, path);
          continue;
        }
        if (directory && expandedPathsRef.current.has(path)) handleCollapse();
        openingPathsRef.current.delete(path);
        if (expandedPathsRef.current.delete(path)) changed = true;
      }
      if (changed) {
        writeExpandedDirectories(window.localStorage, expansionRoot, [
          ...expandedPathsRef.current,
          ...pendingExpandedPaths,
        ]);
      }
    });
    loadExpanded();
    return model.subscribe(loadExpanded);
  }, [directoryEntries, directoryPaths, expansionRoot, load, model, pendingExpandedPaths]);

  return expandedPathsRef;
}
