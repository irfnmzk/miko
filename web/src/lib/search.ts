export function searchWords(query: string): string[] {
  return query.trim().toLowerCase().split(/\s+/).filter(Boolean);
}

export function containsAll(fields: readonly string[], words: readonly string[]): boolean {
  const text = fields.join(" ").toLowerCase();
  return words.every((word) => text.includes(word));
}
