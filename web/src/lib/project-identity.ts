const projectIconColors = [
  { value: "gray", className: "text-gray-600 dark:text-gray-400" },
  { value: "red", className: "text-red-600 dark:text-red-400" },
  { value: "orange", className: "text-orange-600 dark:text-orange-400" },
  { value: "amber", className: "text-amber-600 dark:text-amber-400" },
  { value: "yellow", className: "text-yellow-600 dark:text-yellow-400" },
  { value: "lime", className: "text-lime-600 dark:text-lime-400" },
  { value: "green", className: "text-green-600 dark:text-green-400" },
  { value: "emerald", className: "text-emerald-600 dark:text-emerald-400" },
  { value: "teal", className: "text-teal-600 dark:text-teal-400" },
  { value: "cyan", className: "text-cyan-600 dark:text-cyan-400" },
  { value: "sky", className: "text-sky-600 dark:text-sky-400" },
  { value: "blue", className: "text-blue-600 dark:text-blue-400" },
  { value: "indigo", className: "text-indigo-600 dark:text-indigo-400" },
  { value: "violet", className: "text-violet-600 dark:text-violet-400" },
  { value: "purple", className: "text-purple-600 dark:text-purple-400" },
  { value: "fuchsia", className: "text-fuchsia-600 dark:text-fuchsia-400" },
  { value: "pink", className: "text-pink-600 dark:text-pink-400" },
  { value: "rose", className: "text-rose-600 dark:text-rose-400" },
] as const;

export type ProjectIconColor = (typeof projectIconColors)[number]["value"];

export interface ProjectIdentity {
  monogram: string;
  color: ProjectIconColor;
}

const word = /[\p{L}\p{N}][\p{L}\p{N}\p{M}]*/gu;
const glyph = /\P{M}\p{M}*/gu;
const singleGlyphScript = /^[\p{scx=Han}\p{scx=Hiragana}\p{scx=Katakana}\p{scx=Hangul}]/u;

function splitGlyphs(value: string): string[] {
  return value.match(glyph) ?? [];
}

function upperInitial(value: string): string {
  return splitGlyphs(value.toUpperCase())[0] ?? value;
}

function secondInitial(words: string[], glyphs: string[], first: string): string {
  const digit = glyphs.slice(1).find((candidate) => /\p{N}/u.test(candidate));
  if (digit) return digit;
  const lastWord = words.length > 1 ? splitGlyphs(words.at(-1) ?? "")[0] : glyphs.at(-1);
  return lastWord ?? first;
}

export function projectMonogram(projectName: string): string {
  const words = projectName.normalize("NFKC").trim().match(word) ?? [];
  const firstWord = words[0];
  if (!firstWord) return "PR";
  const glyphs = splitGlyphs(firstWord);
  const first = glyphs[0] ?? "P";
  if (singleGlyphScript.test(first)) return first;
  return `${upperInitial(first)}${upperInitial(secondInitial(words, glyphs, first))}`;
}

function projectColor(projectName: string): ProjectIconColor {
  const seed = projectName.normalize("NFKC").trim().toLocaleLowerCase("en-US") || "project";
  let index = 0;
  for (const character of seed) {
    index = (index * 31 + (character.codePointAt(0) ?? 0)) % projectIconColors.length;
  }
  return projectIconColors[index]?.value ?? "blue";
}

export function projectIconColorClassName(color: ProjectIconColor): string {
  return projectIconColors.find((entry) => entry.value === color)?.className ?? "";
}

export function deriveProjectIdentity(projectName: string): ProjectIdentity {
  return { monogram: projectMonogram(projectName), color: projectColor(projectName) };
}
