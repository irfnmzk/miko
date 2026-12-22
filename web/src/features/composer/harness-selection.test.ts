import { describe, expect, it } from "vite-plus/test";

import type { HarnessCatalog, HarnessOption } from "~/api/types";
import {
  defaultSelection,
  resolveModelOptions,
  resolveSelection,
  withModel,
} from "~/features/composer/harness-selection";

const reasoning: HarnessOption = {
  id: "reasoningEffort",
  label: "Reasoning",
  choices: [
    { id: "low", label: "Low", description: "", isDefault: false },
    { id: "high", label: "High", description: "", isDefault: true },
    { id: "max", label: "Max", description: "", isDefault: false },
  ],
};

const agent: HarnessOption = {
  id: "mode",
  label: "Agent",
  choices: [
    { id: "vibe", label: "Default", description: "", isDefault: true },
    { id: "plan", label: "Plan", description: "", isDefault: false },
  ],
};

const catalogs: HarnessCatalog[] = [
  {
    id: "kiro",
    name: "Kiro",
    costUnit: "credits",
    available: true,
    problem: "",
    slashCommands: [],
    models: [
      {
        id: "default",
        name: "Auto",
        isDefault: true,
        creditMultiplier: 1,
        logo: "",
        images: false,
        options: [agent],
      },
      {
        id: "claude-opus",
        name: "Claude Opus",
        isDefault: false,
        creditMultiplier: 2.2,
        logo: "",
        images: false,
        options: [reasoning, agent],
      },
    ],
  },
];

describe("resolveModelOptions", () => {
  it("falls back to each option's default choice", () => {
    expect(resolveModelOptions(catalogs[0]!.models[1]!, {})).toEqual({
      reasoningEffort: "high",
      mode: "vibe",
    });
  });

  it("keeps valid choices and drops options the model does not offer", () => {
    const options = { reasoningEffort: "max", mode: "plan", speed: "fast" };
    expect(resolveModelOptions(catalogs[0]!.models[1]!, options)).toEqual({
      reasoningEffort: "max",
      mode: "plan",
    });
  });

  it("replaces a choice the option does not list with its default", () => {
    expect(resolveModelOptions(catalogs[0]!.models[1]!, { reasoningEffort: "none" })).toEqual({
      reasoningEffort: "high",
      mode: "vibe",
    });
  });
});

describe("resolveSelection", () => {
  it("uses the harness default model when nothing is remembered", () => {
    expect(defaultSelection(catalogs)).toEqual({
      harness: "kiro",
      model: "default",
      modelOptions: { mode: "vibe" },
    });
    expect(resolveSelection(catalogs, null)).toEqual(defaultSelection(catalogs));
  });

  it("falls back to the harness default when the remembered model is gone", () => {
    const remembered = { harness: "kiro", model: "retired", modelOptions: { mode: "plan" } };
    expect(resolveSelection(catalogs, remembered)?.model).toBe("default");
  });
});

describe("withModel", () => {
  it("drops the reasoning level when the new model has none", () => {
    const current = {
      harness: "kiro",
      model: "claude-opus",
      modelOptions: { reasoningEffort: "max", mode: "plan" },
    };
    expect(withModel(catalogs, current, "kiro", "default")).toEqual({
      harness: "kiro",
      model: "default",
      modelOptions: { mode: "plan" },
    });
  });
});
