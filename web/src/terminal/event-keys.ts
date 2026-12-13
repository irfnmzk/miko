export function resolveEventKeys(event: Pick<KeyboardEvent, "key" | "code">): Set<string> {
  const layoutKey = event.key.toLowerCase();
  const keys = new Set([layoutKey === "esc" ? "escape" : layoutKey]);
  const typesCharacter = event.key.length === 1 || event.key === "Dead";
  const letterCode = typesCharacter ? event.code.match(/^Key([A-Z])$/)?.[1] : undefined;
  if (letterCode) keys.add(letterCode.toLowerCase());
  return keys;
}
