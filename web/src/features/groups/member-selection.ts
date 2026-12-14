export const minimumGroupMembers = 2;
export const maximumGroupMembers = 10;

export function toggleMember(selected: string[], botId: string): string[] {
  if (selected.includes(botId)) return selected.filter((id) => id !== botId);
  if (selected.length >= maximumGroupMembers) return selected;
  return [...selected, botId];
}

export function hasValidMemberCount(selected: string[]): boolean {
  return selected.length >= minimumGroupMembers && selected.length <= maximumGroupMembers;
}
