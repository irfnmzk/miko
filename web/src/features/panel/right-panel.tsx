import { FileDiffIcon, FilesIcon, XIcon } from "lucide-react";
import { Suspense, lazy, useState } from "react";

import type { Item, Session } from "~/api/types";
import { Button } from "~/components/ui/button";
import { ResizeHandle } from "~/components/ui/resize-handle";
import { RightPanelContent } from "~/features/panel/right-panel-content";
import { RightPanelTabButton } from "~/features/panel/right-panel-tab-button";
import { useOpenFilePending } from "~/features/panel/use-open-file-pending";
import { useRightPanelWidth } from "~/features/panel/use-right-panel-width";
import { mobileFullScreenPanelClassName } from "~/lib/mobile-panel";
import { resizableWidthProperty } from "~/lib/use-resizable-width";
import { cn } from "~/lib/utils";
import {
  closeRightPanel,
  rightPanelTab,
  showRightPanelTab,
  useRightPanelStore,
  type RightPanelTab,
} from "~/state/right-panel-store";

const DiffPanel = lazy(() =>
  import("~/features/diff/diff-panel").then((module) => ({ default: module.DiffPanel })),
);

const FilesPanel = lazy(() =>
  import("~/features/files/files-panel").then((module) => ({ default: module.FilesPanel })),
);

export function RightPanel({
  session,
  items,
  rootLabel,
}: {
  session: Session;
  items: readonly Item[];
  rootLabel: string;
}) {
  const tab = useRightPanelStore((state) => rightPanelTab(state, session.id));
  const filesPending = useOpenFilePending(session.id);
  const panelWidth = useRightPanelWidth();
  const [visitedTabs, setVisitedTabs] = useState<ReadonlySet<RightPanelTab>>(() => new Set([tab]));
  if (!visitedTabs.has(tab)) setVisitedTabs(new Set(visitedTabs).add(tab));

  return (
    <div
      ref={panelWidth.observeRow}
      className={cn(
        "relative flex h-full min-h-0 min-w-0 max-w-full shrink-0 flex-col self-stretch border-l border-border bg-background",
        mobileFullScreenPanelClassName,
      )}
      style={{
        [resizableWidthProperty]: `${panelWidth.width}px`,
        width: `var(${resizableWidthProperty})`,
      }}
      data-preview-panel-mode="inline"
      data-right-panel
    >
      <ResizeHandle
        className="max-md:hidden"
        handlers={panelWidth.handlers}
        label="Resize panel"
        aria-valuenow={panelWidth.width}
        aria-valuemin={panelWidth.minWidth}
        aria-valuemax={panelWidth.maxWidth}
      />
      <div
        role="tablist"
        aria-label="Panel"
        className="flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center gap-1 pr-3 pl-2"
        data-right-panel-tabbar
        data-window-controls-clearance
      >
        <RightPanelTabButton
          title="Diff"
          icon={<FileDiffIcon className="size-3 shrink-0" />}
          active={tab === "diff"}
          pending={false}
          onSelect={() => showRightPanelTab(session.id, "diff")}
        />
        <RightPanelTabButton
          title="Files"
          icon={<FilesIcon className="size-3 shrink-0" />}
          active={tab === "files"}
          pending={filesPending}
          onSelect={() => showRightPanelTab(session.id, "files")}
        />
        <Button
          className="ml-auto md:hidden"
          size="icon-xs"
          variant="ghost-muted"
          aria-label="Close panel"
          onClick={() => closeRightPanel(session.id)}
        >
          <XIcon />
        </Button>
      </div>
      <Suspense fallback={null}>
        {visitedTabs.has("diff") ? (
          <RightPanelContent visible={tab === "diff"}>
            <DiffPanel key={session.id} session={session} items={items} />
          </RightPanelContent>
        ) : null}
        {visitedTabs.has("files") ? (
          <RightPanelContent visible={tab === "files"}>
            <FilesPanel key={session.id} session={session} items={items} rootLabel={rootLabel} />
          </RightPanelContent>
        ) : null}
      </Suspense>
    </div>
  );
}
