export const maximumGroupBots = 10;
export const minimumParticipants = 3;

export function hasValidParticipants(botCount: number, peopleCount: number): boolean {
  if (botCount < 1 || botCount > maximumGroupBots) return false;
  return botCount + peopleCount >= minimumParticipants;
}

export function newGroupHint(botCount: number, otherPeopleCount: number): string {
  if (botCount === 0 && otherPeopleCount === 0) {
    return "Pick your bots and people, then write the first message.";
  }
  if (botCount === 0) return "Pick at least one of your bots.";
  if (!hasValidParticipants(botCount, otherPeopleCount + 1)) {
    return "Pick one more bot or person.";
  }
  return "Write the first message to start the group.";
}
