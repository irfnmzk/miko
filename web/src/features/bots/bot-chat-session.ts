import type { Bot, Session } from "~/api/types";

function sessionFromBot(bot: Bot): Session {
  return {
    id: bot.sessionId,
    title: bot.name,
    location: "bot",
    cwd: "",
    projectId: "",
    branch: "",
    baseBranch: "",
    harness: "",
    model: "",
    modelOptions: {},
    running: bot.running,
    createdAt: bot.createdAt,
    updatedAt: bot.updatedAt,
  };
}

export function botChatSession(bot: Bot, known: Session | undefined): Session {
  return { ...(known ?? sessionFromBot(bot)), running: bot.running };
}
