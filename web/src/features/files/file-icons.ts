import {
  createFileTreeIconResolver,
  getBuiltInSpriteSheet,
  type FileTreeIcons,
} from "@pierre/trees";

export const treeLoadingIconName = "tree-icon-loading";

const fileIconSprite = `
<svg xmlns="http://www.w3.org/2000/svg" width="0" height="0" aria-hidden="true">
  <symbol id="${treeLoadingIconName}" viewBox="0 0 24 24">
    <path fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M21 12a9 9 0 1 1-6.219-8.56" />
  </symbol>
</svg>`;

export const fileTreeIcons = {
  set: "complete",
  colored: true,
  spriteSheet: fileIconSprite,
  byFileName: {
    "package.json": "file-tree-builtin-npm",
    "tsconfig.json": "file-tree-builtin-typescript",
    ".oxlintrc.jsonc": "file-tree-builtin-oxc",
    ".oxfmtrc.json": "file-tree-builtin-oxc",
  },
  byFileExtension: {
    heic: "file-tree-builtin-image",
    heif: "file-tree-builtin-image",
  },
} satisfies FileTreeIcons;

const iconResolver = createFileTreeIconResolver(fileTreeIcons);
const spriteContainerId = "miko-file-icon-sprite";

export interface FileIcon {
  name: string;
  token?: string;
}

export function resolveFileIcon(path: string): FileIcon {
  const icon = iconResolver.resolveIcon("file-tree-icon-file", path);
  const token: unknown = icon.token;
  if (token === undefined || typeof token === "string") return icon;
  return iconResolver.resolveIcon("file-tree-icon-file", "file");
}

export function ensureFileIconSprite(target: Document): void {
  if (!target.body || target.getElementById(spriteContainerId)) return;
  const container = target.createElement("div");
  container.id = spriteContainerId;
  container.setAttribute("aria-hidden", "true");
  container.style.position = "absolute";
  container.style.width = "0";
  container.style.height = "0";
  container.style.overflow = "hidden";
  container.style.pointerEvents = "none";
  container.innerHTML = `${getBuiltInSpriteSheet("complete")}${fileIconSprite}`;
  target.body.append(container);
}
