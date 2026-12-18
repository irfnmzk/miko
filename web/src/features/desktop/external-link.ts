export function externalLinkAddress(
  href: string,
  target: string,
  pageOrigin: string,
): string | null {
  if (target !== "_blank" || href === "") return null;
  let parsed: URL;
  try {
    parsed = new URL(href, pageOrigin);
  } catch {
    return null;
  }
  if (parsed.protocol !== "https:" && parsed.protocol !== "http:") return null;
  if (parsed.origin === pageOrigin) return null;
  return parsed.href;
}
