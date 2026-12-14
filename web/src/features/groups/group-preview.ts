import type { Bot, Group } from "~/api/types";
import { replyPreview } from "~/features/bots/reply-preview";

export function groupPreview(group: Group, bots: Bot[]): string {
  const text = replyPreview(group.lastMessage);
  if (text === "") return "";
  if (group.lastSpeakerId === "") return `You: ${text}`;
  const speaker = bots.find((bot) => bot.id === group.lastSpeakerId);
  return speaker ? `${speaker.name}: ${text}` : text;
}
