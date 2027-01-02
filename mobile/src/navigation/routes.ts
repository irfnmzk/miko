import type { ViewerKind } from "@/pages/viewer-kind";
import type { PhoneSettingsSection } from "@/settings/workspace-settings";

export interface BotTarget {
  server: string;
  botId: string;
  name: string;
}

export type Routes = {
  Home: undefined;
  CreateBot: undefined;
  Chat: { server: string; sessionId: string; botId: string; title: string; taskId?: string };
  Tasks: BotTarget;
  TaskDraft: { server: string; botId: string; taskId: string; title: string };
  Screen: BotTarget;
  Bot: BotTarget;
  BotSettings: BotTarget;
  ManageBotAccess: { server: string; botId: string };
  ManageAlwaysAllow: { server: string };
  BotPicture: { server: string; botId: string };
  Model: { server: string; sessionId: string };
  Computer: { server: string; botId: string };
  Page: { server: string; url: string; kind: ViewerKind; title: string };
  Workspaces: undefined;
  WorkspaceSettings: { server: string; name: string };
  WorkspaceSetting: { server: string; section: PhoneSettingsSection };
  WorkspaceSettingDetail: {
    server: string;
    section: PhoneSettingsSection;
    id: string;
    title: string;
  };
  AddWorkspace: undefined;
  Appearance: undefined;
};
