import type { CodeViewDiffItem, CodeViewItem } from "@pierre/diffs";
import type { MouseEvent } from "react";

import { DiffCodeView, type DiffCodeViewHandle } from "~/features/diff/diff-code-view";
import { DiffFileCollapseToggle } from "~/features/diff/diff-file-collapse-toggle";
import { diffHeaderClickAction } from "~/features/diff/diff-header-click";
import { fileDiffPath } from "~/features/diff/diff-rendering";
import { diffThemeName } from "~/features/diff/diff-theme";
import type { CodeViewFileReveal } from "~/features/diff/code-view-file-reveal";
import { useAppearance } from "~/lib/use-appearance";
import { useDiffPanelStore } from "~/state/diff-panel-store";

export function DiffFilesView({
  items,
  loadingLabel,
  fileReveal,
  onToggleFile,
  onOpenFile,
  onFileCollapsedChange,
}: {
  items: CodeViewDiffItem[];
  loadingLabel: string;
  fileReveal: CodeViewFileReveal;
  onToggleFile: (fileKey: string) => void;
  onOpenFile: (filePath: string) => void;
  onFileCollapsedChange: (fileKey: string, collapsed: boolean) => void;
}) {
  const appearance = useAppearance();
  const layout = useDiffPanelStore((state) => state.layout);
  const wordWrap = useDiffPanelStore((state) => state.wordWrap);

  const handleHeaderClick = (event: MouseEvent) => {
    const action = diffHeaderClickAction(event.nativeEvent);
    if (action?.type === "open") onOpenFile(action.filePath);
    else if (action?.type === "toggle") onToggleFile(action.fileKey);
  };
  const renderHeaderPrefix = (item: CodeViewItem<undefined>) => {
    if (item.type !== "diff") return null;
    return (
      <DiffFileCollapseToggle
        filePath={fileDiffPath(item.fileDiff)}
        fileKey={item.id}
        collapsed={item.collapsed === true}
        onToggle={onToggleFile}
      />
    );
  };
  const attachViewer = (handle: DiffCodeViewHandle | null) => fileReveal.attach(handle);

  return (
    <div className="flex min-h-0 flex-1 overflow-hidden">
      <div
        className="min-h-0 min-w-0 flex-1"
        onWheelCapture={fileReveal.cancel}
        onTouchStartCapture={fileReveal.cancel}
        onPointerDownCapture={fileReveal.cancel}
        onKeyDownCapture={fileReveal.cancel}
        onClickCapture={handleHeaderClick}
      >
        <DiffCodeView
          items={items}
          viewerRef={attachViewer}
          loadingLabel={loadingLabel}
          renderHeaderPrefix={renderHeaderPrefix}
          onItemCollapsedChange={onFileCollapsedChange}
          options={{
            diffStyle: layout === "split" ? "split" : "unified",
            overflow: wordWrap ? "wrap" : "scroll",
            theme: diffThemeName(appearance),
            themeType: appearance,
            onPostRender: fileReveal.flush,
          }}
        />
      </div>
    </div>
  );
}
