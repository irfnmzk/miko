const imageExtensions = new Set(["png", "jpg", "jpeg", "gif", "webp", "avif", "bmp", "svg"]);

export function fileNameOf(path: string): string {
  return path.slice(path.lastIndexOf("/") + 1) || path;
}

export function isImagePath(path: string): boolean {
  const name = fileNameOf(path).toLowerCase();
  const dot = name.lastIndexOf(".");
  return dot > 0 && imageExtensions.has(name.slice(dot + 1));
}
