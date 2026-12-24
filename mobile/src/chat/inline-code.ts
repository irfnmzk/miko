const wordJoiner = "\u2060";
const fenceLine = /^ {0,3}(`{3,}|~{3,})/;
const inlineCode = /(`+)([^`\n]+?)\1/g;

function joinedCode(code: string): string {
  return code.replace(/([/-])(?=\S)/g, `$1${wordJoiner}`);
}

function joinLine(line: string): string {
  return line.replace(inlineCode, (_match, ticks: string, code: string) => {
    return `${ticks}${joinedCode(code)}${ticks}`;
  });
}

export function keepInlineCodeTogether(markdown: string): string {
  if (!markdown.includes("`")) return markdown;
  let inFence = false;
  return markdown
    .split("\n")
    .map((line) => {
      if (fenceLine.test(line)) {
        inFence = !inFence;
        return line;
      }
      return inFence ? line : joinLine(line);
    })
    .join("\n");
}
