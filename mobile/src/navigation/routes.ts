import type { ViewerKind } from "@/pages/viewer-kind";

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
  Bot: BotTarget;
  Model: { server: string; sessionId: string };
  Computer: { server: string; botId: string };
  Page: { server: string; url: string; kind: ViewerKind; title: string };
  Workspaces: undefined;
  AddWorkspace: undefined;
  Pair: undefined;
  Appearance: undefined;
};
