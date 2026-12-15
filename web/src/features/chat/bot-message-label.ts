import type { BotMessage } from "~/api/types";
import { BotMessageAnswered, BotMessageReceived, BotMessageReply } from "~/api/types";

export interface BotMessageLabel {
  incoming: boolean;
  from: string;
  to: string;
  joiner: string;
}

export function botMessageLabel(
  message: BotMessage | undefined,
  nameOf: (botId: string) => string | undefined,
): BotMessageLabel {
  const from = nameOf(message?.fromBotId ?? "") ?? "A bot";
  const to = nameOf(message?.toBotId ?? "") ?? "a bot";
  switch (message?.direction) {
    case BotMessageReceived:
      return { incoming: true, from, to, joiner: "→" };
    case BotMessageReply:
      return { incoming: true, from, to, joiner: "replied to" };
    case BotMessageAnswered:
      return { incoming: false, from, to, joiner: "replied to" };
  }
  return { incoming: false, from, to, joiner: "→" };
}
