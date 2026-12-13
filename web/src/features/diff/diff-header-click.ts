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

export type DiffHeaderClickAction =
  | { type: "open"; filePath: string }
  | { type: "toggle"; fileKey: string };

export function diffHeaderClickAction(event: MouseEvent): DiffHeaderClickAction | null {
  const path = event.composedPath();
  if (path.some(isControl)) return null;
  const title = path.find((node) => hasAttribute(node, "data-title"));
  if (title instanceof HTMLElement && title.textContent) {
    return { type: "open", filePath: title.textContent };
  }
  const header = path.find((node) => hasAttribute(node, "data-diffs-header"));
  if (header === undefined || !(header instanceof HTMLElement)) return null;
  const fileKey = headerFileKey(header);
  return fileKey === null ? null : { type: "toggle", fileKey };
}
