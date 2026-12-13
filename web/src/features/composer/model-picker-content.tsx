import { Combobox as ComboboxPrimitive } from "@base-ui/react/combobox";
import type { KeyboardEvent, RefObject } from "react";

import type { HarnessCatalog } from "~/api/types";
import { ComboboxEmpty } from "~/components/ui/combobox-empty";
import { ComboboxSearchInput } from "~/components/ui/combobox-search-input";
import { ModelListRow } from "~/features/composer/model-list-row";
import { ModelPickerSidebar } from "~/features/composer/model-picker-sidebar";
import { useModelPickerContent } from "~/features/composer/use-model-picker-content";
import { cn } from "~/lib/utils";

interface ModelPickerContentProps {
  catalogs: readonly HarnessCatalog[];
  activeHarnessId: string;
  activeModelId: string;
  lockedHarnessId: string | null;
  searchInputRef: RefObject<HTMLInputElement | null>;
  onModelChange: (harnessId: string, modelId: string) => void;
  onRequestClose: () => void;
  onFocusEffort: () => void;
}

function hasModifier(event: KeyboardEvent) {
  return event.altKey || event.ctrlKey || event.metaKey;
}

function focusSidebarButton(input: HTMLElement): boolean {
  const sidebar = input
    .closest("[data-model-picker-content]")
    ?.querySelector("[data-model-picker-sidebar]");
  const button =
    sidebar?.querySelector<HTMLButtonElement>('button[aria-pressed="true"]:not(:disabled)') ??
    sidebar?.querySelector<HTMLButtonElement>("button:not(:disabled)");
  button?.focus();
  return button !== undefined && button !== null;
}

export function ModelPickerContent(props: ModelPickerContentProps) {
  const picker = useModelPickerContent(props);

  const handleSearchKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    const stopBaseUi = () =>
      (event as typeof event & { preventBaseUIHandler?: () => void }).preventBaseUIHandler?.();
    if (event.nativeEvent.isComposing || event.keyCode === 229) {
      stopBaseUi();
      event.stopPropagation();
      return;
    }
    const backToSidebar =
      (event.key === "ArrowLeft" && !event.shiftKey && picker.query.length === 0) ||
      (event.key === "Tab" && event.shiftKey);
    if (picker.showSidebar && !hasModifier(event) && backToSidebar) {
      if (focusSidebarButton(event.currentTarget)) {
        event.preventDefault();
        event.stopPropagation();
        return;
      }
    }
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      props.onRequestClose();
      return;
    }
    const atEnd = event.currentTarget.selectionStart === picker.query.length;
    if (event.key === "ArrowRight" && !hasModifier(event) && !event.shiftKey && atEnd) {
      event.preventDefault();
      event.stopPropagation();
      if (!picker.pickHighlightedIfNew()) props.onFocusEffort();
      return;
    }
    const highlighted = picker.highlightedKey();
    if (event.key === "Enter" && highlighted) {
      stopBaseUi();
      event.preventDefault();
      event.stopPropagation();
      picker.selectKey(highlighted);
      return;
    }
    event.stopPropagation();
  };

  return (
    <div
      className="relative flex w-screen max-w-90 flex-row overflow-hidden max-sm:h-56 max-sm:w-full max-sm:max-w-none"
      data-model-picker-content="true"
    >
      {picker.showSidebar ? (
        <ModelPickerSidebar
          catalogs={props.catalogs}
          selectedHarnessId={picker.selectedHarnessId}
          lockedHarnessId={props.lockedHarnessId}
          onSelectHarness={picker.selectHarness}
          onFocusSearch={picker.focusSearch}
        />
      ) : null}
      <ComboboxPrimitive.Root<string>
        inline
        open
        autoHighlight
        items={picker.allKeys}
        filteredItems={picker.filteredKeys}
        filter={null}
        value={picker.activeKey}
        onItemHighlighted={(key) => picker.setHighlightedKey(typeof key === "string" ? key : null)}
        onValueChange={(key) => {
          if (typeof key === "string") picker.selectKey(key);
        }}
      >
        <div
          className={cn(
            "flex min-h-0 flex-1 flex-col overflow-hidden bg-muted/40",
            picker.showSidebar && "border-l border-border/70",
          )}
        >
          <ComboboxSearchInput
            ref={props.searchInputRef}
            placeholder="Search models..."
            value={picker.query}
            onChange={(event) => picker.setQuery(event.target.value)}
            onKeyDown={handleSearchKeyDown}
            onMouseDown={(event) => event.stopPropagation()}
            onTouchStart={(event) => event.stopPropagation()}
          />
          <div
            className={cn(
              "relative min-h-0 overflow-hidden pr-px",
              picker.items.length > 0 ? "flex-1" : "h-0",
            )}
          >
            <ComboboxPrimitive.List
              className="flex size-full min-w-0 flex-col gap-0.5 overflow-x-hidden overflow-y-auto overscroll-y-contain py-1.5 pr-px pl-2 [scrollbar-gutter:stable] [&::-webkit-scrollbar-track]:my-2"
              data-slot="combobox-list"
            >
              {picker.items.map((item, index) => (
                <ModelListRow
                  key={item.key}
                  item={item}
                  index={index}
                  isSelected={item.key === picker.activeKey}
                />
              ))}
            </ComboboxPrimitive.List>
          </div>
          <ComboboxEmpty className="empty:h-0">No models found</ComboboxEmpty>
        </div>
      </ComboboxPrimitive.Root>
    </div>
  );
}
