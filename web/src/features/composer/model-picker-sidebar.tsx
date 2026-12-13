import { Toolbar } from "@base-ui/react/toolbar";
import { useLayoutEffect, useRef, useState } from "react";

import type { HarnessCatalog } from "~/api/types";
import { ModelPickerSidebarItem } from "~/features/composer/model-picker-sidebar-item";

export function ModelPickerSidebar({
  catalogs,
  selectedHarnessId,
  lockedHarnessId,
  onSelectHarness,
  onFocusSearch,
}: {
  catalogs: readonly HarnessCatalog[];
  selectedHarnessId: string;
  lockedHarnessId: string | null;
  onSelectHarness: (harnessId: string) => void;
  onFocusSearch: () => void;
}) {
  const contentRef = useRef<HTMLDivElement>(null);
  const [indicatorTop, setIndicatorTop] = useState<number | null>(null);

  useLayoutEffect(() => {
    const selected = Array.from(
      contentRef.current?.querySelectorAll<HTMLElement>("[data-model-picker-provider]") ?? [],
    ).find((item) => item.dataset.modelPickerProvider === selectedHarnessId);
    setIndicatorTop(selected ? selected.offsetTop + selected.offsetHeight / 2 - 10 : null);
  }, [selectedHarnessId]);

  return (
    <Toolbar.Root
      className="flex w-11 shrink-0 flex-col overflow-hidden bg-muted/30"
      data-model-picker-sidebar="true"
      aria-label="Harnesses"
      orientation="vertical"
      onKeyDown={(event) => {
        if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
        if (event.key !== "ArrowRight") return;
        event.preventDefault();
        onFocusSearch();
      }}
    >
      <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
        <div ref={contentRef} className="relative flex min-h-full flex-col gap-1 p-1">
          {indicatorTop !== null ? (
            <div
              data-model-picker-selected-indicator="true"
              className="pointer-events-none absolute right-1 z-10 h-5 w-0.75 rounded-full bg-primary transition-[top] duration-200 ease-out forced-colors:bg-[Highlight] motion-reduce:transition-none"
              style={{ top: indicatorTop }}
            />
          ) : null}
          {catalogs.map((catalog) => (
            <ModelPickerSidebarItem
              key={catalog.id}
              catalog={catalog}
              selected={catalog.id === selectedHarnessId}
              locked={lockedHarnessId !== null && catalog.id !== lockedHarnessId}
              onSelect={onSelectHarness}
            />
          ))}
        </div>
      </div>
    </Toolbar.Root>
  );
}
