import type { Bot, Group, Member } from "~/api/types";
import { replyPreview } from "~/features/bots/reply-preview";

export interface PreviewPeople {
  myId: string;
  members: Member[];
}

function personLabel(personId: string, people: PreviewPeople): string {
  if (personId === "" || personId === people.myId) return "You";
  return people.members.find((member) => member.id === personId)?.name ?? "Someone";
}

export function groupPreview(group: Group, bots: Bot[], people: PreviewPeople): string {
  const text = replyPreview(group.lastMessage);
  if (text === "") return "";
  if (group.lastSpeakerId === "") return `${personLabel(group.lastPersonId, people)}: ${text}`;
  const speaker = bots.find((bot) => bot.id === group.lastSpeakerId);
  return speaker ? `${speaker.name}: ${text}` : text;
}
