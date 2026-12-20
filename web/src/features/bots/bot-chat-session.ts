import type { Bot, Session } from "~/api/types";

function sessionFromBot(bot: Bot): Session {
  return {
    id: bot.sessionId,
    title: bot.name,
    location: "bot",
    cwd: "",
    harness: "",
    model: "",
    modelOptions: {},
    running: bot.running,
    canSteer: false,
    background: [],
    createdAt: bot.createdAt,
    updatedAt: bot.updatedAt,
  };
}

export function botChatSession(bot: Bot, known: Session | undefined): Session {
  return { ...(known ?? sessionFromBot(bot)), running: bot.running };
}
