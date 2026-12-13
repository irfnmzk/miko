import { type KeyboardEvent, useState } from "react";

import { addProject, describeError } from "~/api/client";
import type { Folder } from "~/api/types";
import { closeAddProjectDialog } from "~/features/projects/add-project-dialog-store";
import {
  childFolderQuery,
  folderBrowseTarget,
  initialFolderQuery,
  parentFolderQuery,
  projectPathFromQuery,
} from "~/features/projects/folder-query";
import { useFolderListing } from "~/features/projects/use-folder-listing";
import { upsertProject } from "~/state/projects-store";

export type BrowseItem =
  | { kind: "up"; key: string }
  | { kind: "folder"; key: string; folder: Folder };

function visibleFolders(folders: Folder[], filter: string): Folder[] {
  const normalizedFilter = filter.toLowerCase();
  return folders.filter((folder) => folder.name.toLowerCase().startsWith(normalizedFilter));
}

function canBrowseUp(path: string, parent: string): boolean {
  return parent.length > 0 && parent !== path;
}

export function useAddProjectDialog() {
  const [query, setQuery] = useState(initialFolderQuery);
  const [highlightedIndex, setHighlightedIndex] = useState<number | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const target = folderBrowseTarget(query);
  const folderListing = useFolderListing(target.directory);
  const listing = folderListing.listing;
  const folders = listing ? visibleFolders(listing.folders, target.filter) : [];
  const showsUp =
    listing !== null && target.filter.length === 0 && canBrowseUp(listing.path, listing.parent);
  const items: BrowseItem[] = [
    ...(showsUp ? [{ kind: "up" as const, key: "browse:up" }] : []),
    ...folders.map((folder) => ({ kind: "folder" as const, key: `browse:${folder.path}`, folder })),
  ];
  const highlightedItem = highlightedIndex === null ? null : (items[highlightedIndex] ?? null);
  const projectPath = projectPathFromQuery(query);

  function changeQuery(nextQuery: string) {
    setQuery(nextQuery);
    setHighlightedIndex(null);
    setError(null);
  }

  function browse(item: BrowseItem) {
    if (item.kind === "up") {
      changeQuery(parentFolderQuery(target.directory, listing?.parent ?? ""));
      return;
    }
    changeQuery(childFolderQuery(target.directory, item.folder.name));
  }

  async function submit() {
    if (submitting || projectPath.length === 0) return;
    setSubmitting(true);
    setError(null);
    try {
      upsertProject(await addProject(projectPath));
      closeAddProjectDialog();
    } catch (cause) {
      setError(describeError(cause, "Could not add the project."));
    } finally {
      setSubmitting(false);
    }
  }

  function moveHighlight(step: number) {
    if (items.length === 0) return;
    const start = highlightedIndex ?? (step > 0 ? -1 : items.length);
    setHighlightedIndex((start + step + items.length) % items.length);
  }

  function handleEnter(event: KeyboardEvent<HTMLInputElement>) {
    event.preventDefault();
    if (highlightedItem && !(event.metaKey || event.ctrlKey)) {
      browse(highlightedItem);
      return;
    }
    void submit();
  }

  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.nativeEvent.isComposing) return;
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      moveHighlight(event.key === "ArrowDown" ? 1 : -1);
      return;
    }
    if (event.key === "Enter") handleEnter(event);
  }

  return {
    query,
    changeQuery,
    items,
    highlightedIndex,
    setHighlightedIndex,
    hasHighlightedItem: highlightedItem !== null,
    browse,
    submit,
    submitting,
    canSubmit: projectPath.length > 0 && !submitting,
    error,
    listingError: folderListing.error,
    loading: folderListing.loading,
    handleKeyDown,
  };
}
