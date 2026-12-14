import { beforeEach, describe, expect, it } from "vite-plus/test";

import {
  closeBotComputer,
  openBotComputer,
  setBotComputerControl,
  useBotComputerStore,
} from "~/state/bot-computer-store";

describe("bot computer view", () => {
  beforeEach(closeBotComputer);

  it("always opens watching, without control", () => {
    setBotComputerControl(true);

    openBotComputer("bot-1");

    expect(useBotComputerStore.getState()).toMatchObject({ openBotId: "bot-1", control: false });
  });

  it("hands control back when it closes", () => {
    openBotComputer("bot-1");
    setBotComputerControl(true);

    closeBotComputer();

    expect(useBotComputerStore.getState()).toMatchObject({ openBotId: null, control: false });
  });
});
