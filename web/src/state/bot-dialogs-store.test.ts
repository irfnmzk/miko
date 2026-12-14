import { beforeEach, describe, expect, it } from "vite-plus/test";

import {
  closeBotSettingsDialog,
  openBotSettingsDialog,
  useBotDialogsStore,
} from "~/state/bot-dialogs-store";

describe("bot settings dialog", () => {
  beforeEach(() => closeBotSettingsDialog());

  it("opens for the chosen bot", () => {
    openBotSettingsDialog("bot-1");

    expect(useBotDialogsStore.getState().settingsBotId).toBe("bot-1");
  });

  it("closes again", () => {
    openBotSettingsDialog("bot-1");
    closeBotSettingsDialog();

    expect(useBotDialogsStore.getState().settingsBotId).toBeNull();
  });
});
