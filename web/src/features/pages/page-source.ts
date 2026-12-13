import type { PageDirective } from "~/features/pages/page-directives";

export type PageKind = "html" | "image" | "markdown";

const kinds = new Map<string, PageKind>([
  ["html", "html"],
  ["htm", "html"],
  ["svg", "image"],
  ["png", "image"],
  ["jpg", "image"],
  ["jpeg", "image"],
  ["gif", "image"],
  ["webp", "image"],
  ["md", "markdown"],
]);

export interface PageSource {
  readonly path: string;
  readonly kind: PageKind;
  readonly name: string;
}

export function pageSource(file: string): PageSource | null {
  const trimmed = file.trim();
  if (trimmed === "" || trimmed.includes("\\") || trimmed.includes("\u0000")) return null;
  if (trimmed.startsWith("/") || /^[A-Za-z]:/.test(trimmed) || trimmed.startsWith("~")) return null;
  const segments = trimmed.split("/").filter((segment) => segment !== "" && segment !== ".");
  if (segments.length === 0 || segments.includes("..")) return null;
  const name = segments.at(-1) ?? "";
  const extension = name.includes(".") ? (name.split(".").at(-1) ?? "").toLowerCase() : "";
  const kind = kinds.get(extension);
  if (kind === undefined) return null;
  return { path: segments.join("/"), kind, name };
}

export function pageTitle(page: PageDirective, source: PageSource | null): string {
  return page.title?.trim() || source?.name || page.file;
}

export function pageUrl(
  sessionId: string,
  path: string,
  options: { theme?: string; version?: string } = {},
): string {
  const encoded = path.split("/").map(encodeURIComponent).join("/");
  const query = new URLSearchParams();
  if (options.theme) query.set("theme", options.theme);
  if (options.version) query.set("v", options.version);
  const search = query.toString();
  return `/api/sessions/${encodeURIComponent(sessionId)}/raw/${encoded}${search ? `?${search}` : ""}`;
}
