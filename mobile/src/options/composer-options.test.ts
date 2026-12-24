import { describe, expect, it } from "vite-plus/test";

import type { HarnessCatalog, Session } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";

import { canChangeOptions, lockedHarnessId, modelControlText } from "@/options/composer-options";

function session(change: Partial<Session>): Session {
  return {
    id: "s1",
    title: "Scout",
    location: "bot",
    cwd: "",
    harness: "kiro",
    model: "sol",
    modelOptions: { reasoningEffort: "high" },
    running: false,
    canSteer: false,
    background: [],
    createdAt: "2026-12-17T09:00:00Z",
    updatedAt: "2026-12-17T09:00:00Z",
    ...change,
  };
}

const kiro: HarnessCatalog = {
  id: "kiro",
  name: "Kiro",
  costUnit: "credits",
  available: true,
  problem: "",
  slashCommands: [],
  models: [
    {
      id: "sol",
      name: "GPT-5.6 Sol",
      isDefault: true,
      creditMultiplier: 1,
      logo: "openai",
      images: true,
      options: [
        {
          id: "reasoningEffort",
          label: "Effort",
          choices: [
            { id: "low", label: "Low", description: "", isDefault: false },
            { id: "high", label: "High", description: "", isDefault: true },
          ],
        },
      ],
    },
  ],
};

describe("modelControlText", () => {
  it("names the model, its logo and its effort", () => {
    expect(modelControlText([kiro], session({}))).toEqual({
      harnessId: "kiro",
      logo: "openai",
      name: "GPT-5.6 Sol",
      effort: "High",
    });
  });

  it("shows the saved model id before the models load", () => {
    expect(modelControlText([], session({})).name).toBe("sol");
  });

  it("asks to choose when nothing is known yet", () => {
    expect(modelControlText([], undefined).name).toBe("Choose model");
  });
});

describe("lockedHarnessId", () => {
  it("locks the harness only while the bot answers", () => {
    const selection = { harness: "kiro", model: "sol", modelOptions: {} };
    expect(lockedHarnessId(session({}), selection)).toBeNull();
    expect(lockedHarnessId(session({ running: true }), selection)).toBe("kiro");
  });
});

describe("canChangeOptions", () => {
  it("lets only the bot's owner change its model and computer", () => {
    expect(canChangeOptions(botFixture({ ownerId: "me" }), "me")).toBe(true);
    expect(canChangeOptions(botFixture({ ownerId: "rina" }), "me")).toBe(false);
    expect(canChangeOptions(undefined, "me")).toBe(false);
  });
});
