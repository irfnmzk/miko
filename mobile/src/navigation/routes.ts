export interface BotTarget {
  server: string;
  botId: string;
  name: string;
}

export type Routes = {
  Home: undefined;
  Chat: { server: string; sessionId: string; botId: string; title: string };
  Tasks: BotTarget;
  TaskDraft: { server: string; botId: string; taskId: string; title: string };
  Screen: BotTarget;
  Model: { server: string; sessionId: string };
  Computer: { server: string; botId: string };
  Workspaces: undefined;
  AddWorkspace: undefined;
  Pair: undefined;
  Appearance: undefined;
};
