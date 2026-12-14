import { parsePageDirective } from "~/features/pages/page-directives";

const fenceLine = /^\s*(`{3,}|~{3,})/;
const linePrefix = /^\s*(#{1,6}\s+|>\s*|[-*+]\s+\[[ xX]\]\s+|[-*+]\s+|\d+[.)]\s+)/;
const imageOrLink = /!?\[([^\]]*)\]\([^)]*\)/g;
const emphasis = /(\*\*|__|\*|_|~~|`)/g;

function lineText(line: string): string {
  const page = parsePageDirective(line.trim());
  if (page !== null) return page.title ?? "Shared a page";
  return line.replace(linePrefix, "").replace(imageOrLink, "$1").replace(emphasis, "");
}

export function replyPreview(markdown: string): string {
  const words: string[] = [];
  for (const line of markdown.split("\n")) {
    if (fenceLine.test(line)) continue;
    const text = lineText(line).trim();
    if (text !== "") words.push(text);
  }
  return words.join(" ").replace(/\s+/g, " ");
}
