import { Menu as MenuPrimitive } from "@base-ui/react/menu";
import { ChevronRightIcon } from "lucide-react";
import { useRef, useState } from "react";

import type { HarnessOption } from "~/api/types";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuRadioItem } from "~/components/ui/menu-radio-item";
import { MenuRadioItemIndicator } from "~/components/ui/menu-radio-item-indicator";
import { optionRowClassName } from "~/features/composer/effort-column-classes";
import { cn } from "~/lib/utils";

function focusCheckedChoice(popup: HTMLElement | null) {
  const checked = popup?.querySelector<HTMLElement>('[role="menuitemradio"][aria-checked="true"]');
  checked?.focus({ preventScroll: true });
  checked?.scrollIntoView({ block: "nearest" });
}

export function OptionMenuRow({
  option,
  value,
  tabStop,
  onChange,
}: {
  option: HarnessOption;
  value: string;
  tabStop: boolean;
  onChange: (choiceId: string) => void;
}) {
  const [open, setOpen] = useState(false);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const popupRef = useRef<HTMLDivElement>(null);
  const current = option.choices.find((choice) => choice.id === value)?.label ?? "";

  return (
    <MenuPrimitive.Root
      open={open}
      modal={false}
      onOpenChange={setOpen}
      onOpenChangeComplete={(isOpen) => {
        if (isOpen) focusCheckedChoice(popupRef.current);
      }}
    >
      <MenuPrimitive.Trigger
        render={
          <button
            ref={triggerRef}
            type="button"
            data-effort-row
            tabIndex={tabStop ? 0 : -1}
            aria-label={`${option.label}: ${current}`}
            className={cn(optionRowClassName, "data-popup-open:bg-foreground/[0.09]")}
            onKeyDown={(event) => {
              if (event.key !== "ArrowRight") return;
              event.preventDefault();
              event.stopPropagation();
              setOpen(true);
            }}
          />
        }
      >
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-muted-foreground text-xs">{option.label}</span>
          <span className="truncate">{current}</span>
        </span>
        <ChevronRightIcon
          aria-hidden="true"
          className="-me-1 size-3.5 shrink-0 text-muted-foreground"
        />
      </MenuPrimitive.Trigger>
      <MenuPopup
        ref={popupRef}
        side="right"
        align="start"
        sideOffset={6}
        className="max-w-72"
        data-model-picker-option-menu
        onBlur={(event) => {
          const container = event.currentTarget.parentElement ?? event.currentTarget;
          const next = event.relatedTarget;
          if (
            next instanceof Node &&
            !container.contains(next) &&
            !triggerRef.current?.contains(next)
          ) {
            setOpen(false);
          }
        }}
        onKeyDown={(event) => {
          if (event.key !== "ArrowLeft") return;
          event.preventDefault();
          event.stopPropagation();
          setOpen(false);
        }}
      >
        <MenuPrimitive.RadioGroup
          aria-label={option.label}
          value={value}
          onValueChange={(next: string) => {
            if (next !== value) onChange(next);
          }}
        >
          {option.choices.map((choice) => (
            <MenuRadioItem key={choice.id} value={choice.id} closeOnClick>
              <span className="flex items-center gap-3">
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate">{choice.label}</span>
                  {choice.description ? (
                    <span className="line-clamp-2 text-muted-foreground text-xs">
                      {choice.description}
                    </span>
                  ) : null}
                </span>
                {choice.isDefault ? (
                  <span className="text-muted-foreground/70 text-xs">Default</span>
                ) : null}
                <MenuRadioItemIndicator />
              </span>
            </MenuRadioItem>
          ))}
        </MenuPrimitive.RadioGroup>
      </MenuPopup>
    </MenuPrimitive.Root>
  );
}
