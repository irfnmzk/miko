import type { FileTree } from "@pierre/trees";
import { type RefObject, useEffect, useRef } from "react";

import type { TreeEntry } from "~/features/files/tree-entry";

interface TreeRevealInput {
  model: FileTree;
  selectedPath: string | null;
  revealId: number;
  entryKinds: ReadonlyMap<string, TreeEntry["kind"]>;
  treeSelectionRef: RefObject<string | null>;
  syncingSelectionRef: RefObject<boolean>;
  followedRevealRef: RefObject<string | null>;
  onRevealStart: () => void;
}

function expandAncestors(model: FileTree, selectedPath: string) {
  let ancestorPath = "";
  for (const segment of selectedPath.split("/").slice(0, -1)) {
    ancestorPath = ancestorPath ? `${ancestorPath}/${segment}` : segment;
    const item = model.getItem(`${ancestorPath}/`) ?? model.getItem(ancestorPath);
    if (item && "expand" in item) item.expand();
  }
}

export function useTreeReveal({
  model,
  selectedPath,
  revealId,
  entryKinds,
  treeSelectionRef,
  syncingSelectionRef,
  followedRevealRef,
  onRevealStart,
}: TreeRevealInput) {
  const handledRevealRef = useRef<{ path: string; revealId: number } | null>(null);

  useEffect(() => {
    if (!selectedPath) {
      handledRevealRef.current = null;
      followedRevealRef.current = null;
      return;
    }
    const selectedKind = entryKinds.get(selectedPath);
    if (selectedKind === undefined) {
      handledRevealRef.current = null;
      return;
    }
    const handled = handledRevealRef.current;
    if (handled?.path === selectedPath && handled.revealId === revealId) return;
    const selectedTreePath = selectedKind === "directory" ? `${selectedPath}/` : selectedPath;
    const selectedItem = model.getItem(selectedTreePath);
    if (!selectedItem) return;

    const selectedInTree = model
      .getSelectedPaths()
      .some((path) => path.replace(/\/$/, "") === selectedPath);
    handledRevealRef.current = { path: selectedPath, revealId };
    if (selectedInTree && treeSelectionRef.current === selectedPath) {
      treeSelectionRef.current = null;
      followedRevealRef.current = null;
      return;
    }
    treeSelectionRef.current = null;

    syncingSelectionRef.current = true;
    onRevealStart();
    model.closeSearch();
    for (const path of model.getSelectedPaths()) model.getItem(path)?.deselect();
    expandAncestors(model, selectedPath);
    if ("expand" in selectedItem) selectedItem.expand();
    selectedItem.select();
    model.scrollToPath(selectedTreePath, { focus: true, offset: "center" });
    followedRevealRef.current = selectedTreePath;
    queueMicrotask(() => {
      syncingSelectionRef.current = false;
    });
  }, [
    entryKinds,
    model,
    selectedPath,
    revealId,
    treeSelectionRef,
    syncingSelectionRef,
    followedRevealRef,
    onRevealStart,
  ]);
}
