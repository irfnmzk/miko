import {
  fileName,
  filePickerResultLimit,
  normalizedPathQuery,
} from "~/features/files/file-path-ranking";

export interface FilePickerMatch {
  readonly name: string;
  readonly nameMatchIndices: readonly number[];
  readonly path: string;
  readonly pathMatchIndices: readonly number[];
}

const combiningAccentRanges: ReadonlyArray<readonly [number, number]> = [
  [0x0300, 0x036f],
  [0x1ab0, 0x1aff],
  [0x1dc0, 0x1dff],
  [0xfe20, 0xfe2f],
];

function isCombiningAccent(char: string): boolean {
  const code = char.codePointAt(0) ?? 0;
  return combiningAccentRanges.some(([start, end]) => code >= start && code <= end);
}

function foldCharacter(char: string) {
  return Array.from(char.normalize("NFD"))
    .filter((part) => !isCombiningAccent(part))
    .join("");
}

function composedCharacters(text: string): string[] {
  const chars: string[] = [];
  for (const char of text) {
    const previous = chars.at(-1);
    if (
      previous !== undefined &&
      char >= "̀" &&
      (previous + char).normalize("NFC") !== previous.normalize("NFC") + char.normalize("NFC")
    ) {
      chars[chars.length - 1] = previous + char;
    } else {
      chars.push(char);
    }
  }
  return chars;
}

function lowercaseSourceSpans(value: string, lowered: string): Array<readonly [number, number]> {
  const spans: Array<readonly [number, number]> = [];
  if (lowered.length === value.length) return spans;
  let sourceOffset = 0;
  for (const char of value) {
    const span = [sourceOffset, sourceOffset + char.length] as const;
    for (let count = char.toLowerCase().length; count > 0; count -= 1) spans.push(span);
    sourceOffset = span[1];
  }
  return spans;
}

function findMatchIndices(value: string, rawQueryChars: readonly string[]): number[] | null {
  const queryChars = rawQueryChars.map(foldCharacter).filter((char) => char.length > 0);
  if (queryChars.length === 0) return [];

  const normalizedValue = value.toLowerCase();
  const sourceSpans = lowercaseSourceSpans(value, normalizedValue);
  const indices: number[] = [];
  let queryIndex = 0;
  let offset = 0;
  let highlighting = false;

  for (const char of composedCharacters(normalizedValue)) {
    const folded = foldCharacter(char);
    const start = sourceSpans[offset]?.[0] ?? offset;
    const end = sourceSpans[offset + char.length - 1]?.[1] ?? offset + char.length;
    offset += char.length;

    if (folded.length > 0 && queryIndex === queryChars.length) break;
    if (folded.length === 0 ? highlighting : folded === queryChars[queryIndex]) {
      for (let index = Math.max(start, (indices.at(-1) ?? -1) + 1); index < end; index += 1) {
        indices.push(index);
      }
      if (folded.length > 0) queryIndex += 1;
      highlighting = true;
    } else if (folded.length > 0) {
      highlighting = false;
    }
  }

  return queryIndex === queryChars.length ? indices : null;
}

export function groupMatchRanges(indices: readonly number[]): Array<readonly [number, number]> {
  const ranges: Array<[number, number]> = [];
  for (const index of indices) {
    const previous = ranges.at(-1);
    if (previous && previous[1] === index) previous[1] = index + 1;
    else ranges.push([index, index + 1]);
  }
  return ranges;
}

export function filePickerMatches(
  paths: readonly string[],
  rawQuery: string,
  limit = filePickerResultLimit,
): FilePickerMatch[] {
  if (limit <= 0) return [];
  const queryChars = composedCharacters(normalizedPathQuery(rawQuery));
  return paths.slice(0, limit).map((path) => {
    const name = fileName(path);
    return {
      name,
      nameMatchIndices: findMatchIndices(name, queryChars) ?? [],
      path,
      pathMatchIndices: findMatchIndices(path, queryChars) ?? [],
    };
  });
}
