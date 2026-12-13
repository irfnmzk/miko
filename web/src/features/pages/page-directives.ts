export interface PageDirective {
  readonly file: string;
  readonly title: string | null;
}

export type MessagePart =
  | { readonly kind: "markdown"; readonly line: number; readonly text: string }
  | { readonly kind: "page"; readonly line: number; readonly page: PageDirective };

export const maxPagesPerMessage = 8;

const directiveLine = /^::miko-page\{file="([^"]+)"(?:\s+title="([^"]*)")?\}\s*$/;
const fenceLine = /^ {0,3}(`{3,}|~{3,})/;

interface Fence {
  readonly marker: string;
  readonly length: number;
}

function nextFence(line: string, open: Fence | null): Fence | null | undefined {
  const match = fenceLine.exec(line);
  const run = match?.[1];
  if (match === null || run === undefined) return undefined;
  const marker = run.charAt(0);
  const rest = line.slice(match[0].length);
  if (open === null) {
    if (marker === "`" && rest.includes("`")) return undefined;
    return { marker, length: run.length };
  }
  const closes = marker === open.marker && run.length >= open.length && rest.trim() === "";
  return closes ? null : undefined;
}

export function parsePageDirective(line: string): PageDirective | null {
  const match = directiveLine.exec(line);
  const file = match?.[1];
  if (file === undefined) return null;
  return { file, title: match?.[2] || null };
}

export function splitPageDirectives(text: string): MessagePart[] {
  if (!text.includes("::miko-page{"))
    return text === "" ? [] : [{ kind: "markdown", line: 0, text }];
  const parts: MessagePart[] = [];
  let buffer: string[] = [];
  let start = 0;
  let fence: Fence | null = null;
  let pages = 0;

  const flush = () => {
    const chunk = buffer.join("\n");
    if (chunk.trim() !== "") parts.push({ kind: "markdown", line: start, text: chunk });
    buffer = [];
  };

  for (const [index, line] of text.split("\n").entries()) {
    if (buffer.length === 0) start = index;
    const changed = nextFence(line, fence);
    if (changed !== undefined) {
      fence = changed;
      buffer.push(line);
      continue;
    }
    const page = fence === null && pages < maxPagesPerMessage ? parsePageDirective(line) : null;
    if (page === null) {
      buffer.push(line);
      continue;
    }
    flush();
    parts.push({ kind: "page", line: index, page });
    pages += 1;
  }
  flush();
  return parts;
}

export function pageDirectives(text: string): PageDirective[] {
  return splitPageDirectives(text).flatMap((part) => (part.kind === "page" ? [part.page] : []));
}
