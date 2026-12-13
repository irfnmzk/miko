interface FileEditorDismissalOptions {
  root: HTMLElement;
  clearSelections: () => void;
}

function clearFileEditorNativeSelection(root: HTMLElement): void {
  const selection = root.ownerDocument.getSelection();
  if (!selection || selection.rangeCount === 0) return;
  const shadowRoot = root.querySelector("diffs-container")?.shadowRoot;
  let node: Node | undefined;
  try {
    node = shadowRoot
      ? selection.getComposedRanges({ shadowRoots: [shadowRoot] })[0]?.startContainer
      : (selection.anchorNode ?? undefined);
  } catch {
    node = selection.anchorNode ?? undefined;
  }
  if (node && (root.contains(node) || shadowRoot?.contains(node))) selection.removeAllRanges();
}

function dismissFileEditorInteraction({ root, clearSelections }: FileEditorDismissalOptions) {
  clearSelections();
  const activeElement = root.querySelector("diffs-container")?.shadowRoot?.activeElement;
  if (activeElement instanceof HTMLElement) activeElement.blur();
  clearFileEditorNativeSelection(root);
}

function isFileEditorFocused(root: HTMLElement): boolean {
  const file = root.querySelector<HTMLElement>("diffs-container");
  return file?.shadowRoot?.activeElement?.hasAttribute("data-content") === true;
}

export function installFileEditorDismissal(options: FileEditorDismissalOptions): () => void {
  const { root } = options;
  const handlePointerDown = (event: PointerEvent) => {
    if (event.composedPath().includes(root)) return;
    dismissFileEditorInteraction(options);
  };
  const handleKeyDown = (event: KeyboardEvent) => {
    if (event.key !== "Escape" || !isFileEditorFocused(root)) return;
    event.stopImmediatePropagation();
    if (event.isComposing) return;
    event.preventDefault();
    dismissFileEditorInteraction(options);
  };

  const ownerDocument = root.ownerDocument;
  ownerDocument.addEventListener("pointerdown", handlePointerDown, true);
  ownerDocument.addEventListener("keydown", handleKeyDown, true);
  return () => {
    ownerDocument.removeEventListener("pointerdown", handlePointerDown, true);
    ownerDocument.removeEventListener("keydown", handleKeyDown, true);
  };
}
