function isControl(node: EventTarget): boolean {
  return node instanceof HTMLButtonElement || node instanceof HTMLAnchorElement;
}

function hasAttribute(node: EventTarget, name: string): node is HTMLElement {
  return node instanceof HTMLElement && node.hasAttribute(name);
}

function headerFileKey(header: HTMLElement): string | null {
  const root = header.getRootNode();
  if (!(root instanceof ShadowRoot)) return null;
  const control = root.host.querySelector("[data-diff-file-key]");
  return control?.getAttribute("data-diff-file-key") ?? null;
}

export function diffHeaderToggleKey(event: MouseEvent): string | null {
  const path = event.composedPath();
  if (path.some(isControl)) return null;
  const header = path.find((node) => hasAttribute(node, "data-diffs-header"));
  if (header === undefined || !(header instanceof HTMLElement)) return null;
  return headerFileKey(header);
}
