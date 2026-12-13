import type { CodeViewDiffItem, CodeViewItem } from "@pierre/diffs";
import { CodeView, type CodeViewHandle, WorkerPoolContext } from "@pierre/diffs/react";
import type { ReactNode, Ref } from "react";

import { DiffPanelLoadingState } from "~/features/diff/diff-panel-loading-state";
import { preferredHighlighter } from "~/features/diff/diff-theme";
import { diffViewCss } from "~/features/diff/diff-view-css";
import { useDiffWorkerPool, useDiffWorkerPoolReady } from "~/features/diff/use-diff-worker-pool";
import type { Appearance } from "~/lib/use-appearance";

export type DiffCodeViewHandle = CodeViewHandle<undefined, undefined>;

export interface DiffCodeViewOptions {
  diffStyle: "split" | "unified";
  overflow: "wrap" | "scroll";
  theme: string;
  themeType: Appearance;
  onPostRender: () => void;
}

const itemMetrics = {
  diffHeaderHeight: 32,
  hunkSeparatorHeight: 24,
  spacing: 0,
  paddingTop: 0,
  paddingBottom: 8,
};

const layout = { paddingTop: 0, paddingBottom: 0, gap: 0 };

export function DiffCodeView({
  items,
  options,
  viewerRef,
  loadingLabel,
  renderHeaderPrefix,
  onItemCollapsedChange,
}: {
  items: CodeViewDiffItem[];
  options: DiffCodeViewOptions;
  viewerRef: Ref<DiffCodeViewHandle>;
  loadingLabel: string;
  renderHeaderPrefix: (item: CodeViewItem<undefined>) => ReactNode;
  onItemCollapsedChange: (fileKey: string, collapsed: boolean) => void;
}) {
  const workerPool = useDiffWorkerPool();
  const ready = useDiffWorkerPoolReady(workerPool);
  if (!ready) return <DiffPanelLoadingState label={loadingLabel} />;
  return (
    <WorkerPoolContext value={workerPool}>
      <CodeView
        ref={viewerRef}
        className="diff-render-surface [--code-background:var(--background)] outline-none h-full min-h-0 overflow-auto"
        items={items}
        renderHeaderPrefix={renderHeaderPrefix}
        options={{
          diffStyle: options.diffStyle,
          overflow: options.overflow,
          theme: options.theme,
          themeType: options.themeType,
          lineDiffType: "none",
          preferredHighlighter,
          stickyHeaders: true,
          onPostRender: options.onPostRender,
          onItemCollapsedChange: (_item, nextItem) =>
            onItemCollapsedChange(nextItem.id, nextItem.collapsed === true),
          unsafeCSS: diffViewCss,
          itemMetrics,
          layout,
        }}
      />
    </WorkerPoolContext>
  );
}
