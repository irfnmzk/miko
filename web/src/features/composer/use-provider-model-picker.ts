import { useRef, useState } from "react";

import type { HarnessCatalog, HarnessModel } from "~/api/types";
import { effortWord } from "~/features/composer/effort-options";
import { findModel, type HarnessSelection } from "~/features/composer/harness-selection";

export interface ComposerModelPicker {
  catalogs: readonly HarnessCatalog[];
  selection: HarnessSelection | null;
  model: HarnessModel | null;
  modelLabel: string;
  effortWord: string | null;
  lockedHarnessId: string | null;
  disabled: boolean;
  ready: boolean;
  changeModel: (harnessId: string, modelId: string) => void;
  changeOption: (optionId: string, choiceId: string) => void;
}

export function composerModelPicker(input: {
  catalogs: readonly HarnessCatalog[];
  selection: HarnessSelection | null;
  lockedHarnessId: string | null;
  changeModel: (harnessId: string, modelId: string) => void;
  changeOption: (optionId: string, choiceId: string) => void;
}): ComposerModelPicker {
  const { selection } = input;
  const model = selection ? findModel(input.catalogs, selection.harness, selection.model) : null;
  return {
    ...input,
    model,
    modelLabel: model?.name ?? selection?.model ?? "",
    effortWord: effortWord(model, selection),
    disabled: input.catalogs.length === 0,
    ready: input.catalogs.some((catalog) => catalog.available),
  };
}

function lockBackgroundScroll() {
  const { documentElement, body } = document;
  const previousOverscroll = documentElement.style.overscrollBehavior;
  const previousOverflow = body.style.overflow;
  documentElement.style.overscrollBehavior = "contain";
  body.style.overflow = "hidden";
  return () => {
    documentElement.style.overscrollBehavior = previousOverscroll;
    body.style.overflow = previousOverflow;
  };
}

export function usePickerPopup(picker: ComposerModelPicker) {
  const [open, setOpenState] = useState(false);
  const searchInputRef = useRef<HTMLInputElement>(null);
  const popupElementRef = useRef<HTMLDivElement | null>(null);

  const focusEffort = (rows: "levels" | "any") => {
    const column = popupElementRef.current?.querySelector("[data-model-picker-effort]");
    const level =
      column?.querySelector<HTMLElement>(
        '[data-effort-level][aria-checked="true"]:not(:disabled)',
      ) ?? column?.querySelector<HTMLElement>("[data-effort-level]:not(:disabled)");
    const row =
      level ??
      (rows === "any"
        ? column?.querySelector<HTMLElement>("[data-effort-row]:not(:disabled)")
        : null);
    row?.focus({ preventScroll: true });
    row?.scrollIntoView({ block: "nearest" });
  };

  return {
    open,
    setOpen: (next: boolean) => setOpenState(next && !picker.disabled),
    searchInputRef,
    popupRef: (popup: HTMLDivElement | null) => {
      popupElementRef.current = popup;
      const unlock = popup === null ? () => undefined : lockBackgroundScroll();
      return () => {
        popupElementRef.current = null;
        unlock();
      };
    },
    focusEffort,
    changeModel: (harnessId: string, modelId: string) => {
      picker.changeModel(harnessId, modelId);
      window.requestAnimationFrame(() => focusEffort("levels"));
    },
  };
}
