const foldCharacters = (text: string) =>
  text.replace(/ς/g, "σ").replace(/[‘’]/g, "'").replace(/[“”]/g, '"');

function foldSearchCase(text: string): string {
  const lowered = foldCharacters(text.toLowerCase());
  if (lowered.length === text.length) return lowered;

  let folded = "";
  for (const character of text) {
    const loweredCharacter = foldCharacters(character.toLowerCase()).replace("i\u0307", "i");
    folded += loweredCharacter.length === character.length ? loweredCharacter : character;
  }
  return folded;
}

const escapeRegExp = (text: string) => text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

function scanSearchOccurrences(
  text: string,
  query: string,
  offsets?: number[],
  lengths?: number[],
): number {
  if (text.length === 0 || query.length === 0) return 0;

  const foldedText = foldSearchCase(text);
  const foldedQuery = foldSearchCase(query);
  const words = foldedQuery.split(/\s+/);
  if (words.length > 1) {
    let count = 0;
    const anchor = words[0] === "" ? "(?<!\\s)" : "";
    const pattern = new RegExp(anchor + words.map(escapeRegExp).join("\\s+"), "g");
    for (const match of foldedText.matchAll(pattern)) {
      if (match[0].length === 0) continue;
      offsets?.push(match.index);
      lengths?.push(match[0].length);
      count += 1;
    }
    return count;
  }

  let count = 0;
  let cursor = 0;
  while (cursor <= foldedText.length - foldedQuery.length) {
    const offset = foldedText.indexOf(foldedQuery, cursor);
    if (offset === -1) break;
    offsets?.push(offset);
    lengths?.push(foldedQuery.length);
    count += 1;
    cursor = offset + foldedQuery.length;
  }
  return count;
}

export function countSearchOccurrences(text: string, query: string): number {
  return scanSearchOccurrences(text, query);
}

export function findSearchOccurrences(text: string, query: string, lengths?: number[]): number[] {
  const offsets: number[] = [];
  scanSearchOccurrences(text, query, offsets, lengths);
  return offsets;
}
