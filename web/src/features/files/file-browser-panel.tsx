import type { GitStatusEntry } from "@pierre/trees";
import { FileTree } from "@pierre/trees/react";
import { ChevronsDownUpIcon, ChevronsUpDownIcon } from "lucide-react";
import { useRef } from "react";

import { RefreshIcon } from "~/components/ui/refresh-icon";
import { FileSearchField } from "~/features/files/file-search-field";
import { fileTreeStyle, titleClippedTreeRow } from "~/features/files/file-tree-theme";
import { TreeHeaderButton } from "~/features/files/tree-header-button";
import { useFileTreeBrowser } from "~/features/files/use-file-tree-browser";
import { isModShortcut, platformIsMac } from "~/lib/mod-shortcut";
import { useAppearance } from "~/lib/use-appearance";

export function FileBrowserPanel({
  sessionId,
  selectedPath,
  revealId,
  changedFiles,
  indexedPaths,
  refreshKey,
  onOpenFile,
  onRefresh,
}: {
  sessionId: string;
  selectedPath: string | null;
  revealId: number;
  changedFiles: readonly GitStatusEntry[];
  indexedPaths: readonly string[];
  refreshKey: number;
  onOpenFile: (path: string) => void;
  onRefresh: () => void;
}) {
  const appearance = useAppearance();
  const searchInputRef = useRef<HTMLInputElement>(null);
  const browser = useFileTreeBrowser({
    sessionId,
    selectedPath,
    revealId,
    changedFiles,
    indexedPaths,
    refreshKey,
    onOpenFile,
    onRefresh,
  });
  const expandLabel = browser.collapsesAll ? "Collapse all folders" : "Expand all folders";
  const loadingVisible = browser.hasEntries && !browser.hasNoSearchMatches;

  return (
    <div
      className="flex min-h-0 flex-1 flex-col bg-background"
      data-file-browser-panel={sessionId}
      onWheel={browser.stopFollowingReveal}
      onPointerDown={browser.stopFollowingReveal}
      onKeyDown={(event) => {
        browser.stopFollowingReveal();
        if (!isModShortcut(event, "f", platformIsMac(navigator.platform))) return;
        event.preventDefault();
        searchInputRef.current?.focus();
        searchInputRef.current?.select();
      }}
    >
      <div
        className="flex h-10 min-h-10 shrink-0 items-center gap-1 border-b border-border/60 bg-background px-2 in-data-[preview-panel-mode=inline]:mb-1 in-data-[preview-panel-mode=inline]:h-9 in-data-[preview-panel-mode=inline]:min-h-9 in-data-[preview-panel-mode=inline]:border-b-transparent"
        data-surface-subheader
      >
        <TreeHeaderButton
          label="Refresh session files"
          tooltip={browser.isPending ? "Refreshing…" : "Refresh files"}
          onClick={browser.refresh}
        >
          <RefreshIcon refreshing={browser.isPending} />
        </TreeHeaderButton>
        <FileSearchField
          ref={searchInputRef}
          value={browser.query}
          onValueChange={browser.changeQuery}
          onClose={browser.closeSearch}
        />
        {browser.hasDirectories ? (
          <TreeHeaderButton
            label={expandLabel}
            tooltip={expandLabel}
            onClick={browser.toggleAllDirectories}
          >
            {browser.collapsesAll ? (
              <ChevronsDownUpIcon className="size-3.5" />
            ) : (
              <ChevronsUpDownIcon className="size-3.5" />
            )}
          </TreeHeaderButton>
        ) : null}
      </div>
      {browser.error ? (
        <button
          type="button"
          onClick={browser.refresh}
          className="p-4 text-left text-xs leading-relaxed text-destructive"
        >
          {browser.error} Click to retry.
        </button>
      ) : null}
      {browser.query.trim() && browser.searchTruncated ? (
        <div className="px-3 py-1 text-xs text-muted-foreground">
          More matches available. Refine your search.
        </div>
      ) : null}
      {!browser.ready ? (
        <div
          role="status"
          className={loadingVisible ? "sr-only" : "px-3 py-1 text-xs text-muted-foreground"}
        >
          Loading files…
        </div>
      ) : null}
      {browser.hasNoSearchMatches ? (
        <div role="status" className="px-3 py-4 text-xs text-muted-foreground">
          No matching files.
        </div>
      ) : (
        <FileTree
          model={browser.model}
          aria-label="Session files"
          className="min-h-0 flex-1 overflow-hidden"
          onClickCapture={(event) => {
            if (event.defaultPrevented) return;
            browser.reopenSelectedFile(event.nativeEvent);
          }}
          style={fileTreeStyle(appearance)}
          onPointerOver={titleClippedTreeRow}
        />
      )}
    </div>
  );
}
