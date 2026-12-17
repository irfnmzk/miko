import { Popover as PopoverPrimitive } from "@base-ui/react/popover";

import { ProviderIcon } from "~/components/icons/provider-icon";
import { PopoverPopup } from "~/components/ui/popover-popup";
import { composerControlClassName } from "~/features/chat/composer-control-classes";
import { ComposerEffortColumn } from "~/features/composer/composer-effort-column";
import { EffortTriggerSuffix } from "~/features/composer/effort-trigger-suffix";
import { ModelPickerConnect } from "~/features/composer/model-picker-connect";
import { ModelPickerContent } from "~/features/composer/model-picker-content";
import {
  type ComposerModelPicker,
  usePickerPopup,
} from "~/features/composer/use-provider-model-picker";
import { cn } from "~/lib/utils";

export function ProviderModelPicker({ picker }: { picker: ComposerModelPicker }) {
  const popup = usePickerPopup(picker);
  const triggerLabel = picker.modelLabel || "Choose model";
  const ariaLabel = [triggerLabel, picker.effortWord].filter(Boolean).join(", ");

  return (
    <PopoverPrimitive.Root open={popup.open} onOpenChange={popup.setOpen}>
      <PopoverPrimitive.Trigger
        render={
          <button
            type="button"
            aria-label={ariaLabel}
            data-chat-provider-model-picker="true"
            disabled={picker.disabled}
            className={composerControlClassName(
              "sm",
              cn(
                "group/model-trigger min-w-13 shrink justify-between whitespace-nowrap",
                "data-popup-open:bg-accent data-popup-open:text-foreground",
              ),
            )}
          />
        }
      >
        <span className="flex min-w-0 flex-1 items-center gap-1.5">
          <span data-chat-provider-model-picker-icon className="contents">
            <ProviderIcon
              harnessId={picker.selection?.harness ?? ""}
              logo={picker.model?.logo ?? ""}
              className="size-4"
              iconClassName="size-4"
            />
          </span>
          <span
            className="min-w-0 max-w-56 flex-1 truncate overflow-hidden"
            data-chat-provider-model-picker-label="true"
          >
            {triggerLabel}
          </span>
          {picker.effortWord ? <EffortTriggerSuffix word={picker.effortWord} /> : null}
        </span>
      </PopoverPrimitive.Trigger>
      <PopoverPopup
        ref={popup.popupRef}
        initialFocus={popup.searchInputRef}
        align="end"
        side="top"
        collisionAvoidance={{ side: "shift", align: "shift" }}
        className="before:hidden"
        padding="none"
        touchBackdrop
      >
        <div className="flex max-h-(--available-height) flex-col">
          <div
            className={cn("flex min-h-0 max-sm:h-auto max-sm:flex-col", picker.ready && "h-86.5")}
          >
            {picker.ready ? null : <ModelPickerConnect />}
            {picker.ready ? (
              <ModelPickerContent
                catalogs={picker.catalogs}
                activeHarnessId={picker.selection?.harness ?? ""}
                activeModelId={picker.selection?.model ?? ""}
                lockedHarnessId={picker.lockedHarnessId}
                searchInputRef={popup.searchInputRef}
                onModelChange={popup.changeModel}
                onRequestClose={() => popup.setOpen(false)}
                onFocusEffort={() => popup.focusEffort("any")}
              />
            ) : null}
            {picker.ready ? (
              <div
                data-model-picker-effort
                className="flex min-h-0 w-48 flex-col border-l border-border/70 bg-muted/40 max-sm:h-64 max-sm:w-full max-sm:border-t max-sm:border-l-0 sm:shrink-0"
                onKeyDown={(event) => {
                  if (event.key !== "ArrowLeft" || event.altKey || event.ctrlKey || event.metaKey) {
                    return;
                  }
                  event.preventDefault();
                  event.stopPropagation();
                  popup.searchInputRef.current?.focus();
                }}
              >
                <ComposerEffortColumn
                  model={picker.model}
                  selection={picker.selection}
                  modelLabel={triggerLabel}
                  onOptionChange={picker.changeOption}
                />
              </div>
            ) : null}
          </div>
        </div>
      </PopoverPopup>
    </PopoverPrimitive.Root>
  );
}
