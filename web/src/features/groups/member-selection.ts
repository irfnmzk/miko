export const maximumGroupBots = 10;
const minimumPeople = 2;
const minimumBotsAlone = 2;

export function hasValidParticipants(botCount: number, peopleCount: number): boolean {
  if (botCount > maximumGroupBots) return false;
  return peopleCount >= minimumPeople || botCount >= minimumBotsAlone;
}

export function newGroupHint(botCount: number, otherPeopleCount: number): string {
  if (botCount === 0 && otherPeopleCount === 0) {
    return "Pick people to talk with, and bots if you like, then write the first message.";
  }
  if (botCount === 1 && otherPeopleCount === 0) {
    return "Add a person or another bot. To talk with one bot, use its own chat.";
  }
  return "Write the first message to start the group.";
}
