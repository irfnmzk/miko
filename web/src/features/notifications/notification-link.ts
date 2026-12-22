export const openPathMessage = "miko:open-path";

function propertyOf(value: unknown, name: string): unknown {
  if (typeof value !== "object" || value === null) return undefined;
  const property: unknown = Reflect.get(value, name);
  return property;
}

export function pathInsideMiko(value: unknown): string | null {
  if (typeof value !== "string" || !value.startsWith("/") || value.startsWith("//")) return null;
  if (value.includes("\\")) return null;
  return value;
}

export function pathFromWorkerMessage(data: unknown): string | null {
  if (propertyOf(data, "type") !== openPathMessage) return null;
  return pathInsideMiko(propertyOf(data, "path"));
}

export function pathFromDesktopEvent(detail: unknown): string | null {
  return pathInsideMiko(propertyOf(detail, "path"));
}
