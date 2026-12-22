import { describe, expect, it } from "vite-plus/test";

import type { HarnessCatalog } from "~/api/types";
import { harnessRowLine } from "~/features/harnesses/harness-row-text";

function catalog(overrides: Partial<HarnessCatalog>): HarnessCatalog {
  return {
    id: "miko",
    name: "miko",
    costUnit: "usd",
    available: true,
    problem: "",
    models: [],
    slashCommands: [],
    ...overrides,
  };
}

describe("harnessRowLine", () => {
  it("counts the models of a ready harness", () => {
    const model = {
      id: "a",
      name: "A",
      isDefault: true,
      creditMultiplier: 0,
      logo: "",
      images: false,
      options: [],
    };
    expect(harnessRowLine(catalog({ models: [model] }))).toBe("1 model");
  });

  it("shows why a harness is not ready", () => {
    expect(harnessRowLine(catalog({ available: false, problem: "Install Kiro." }))).toBe(
      "Install Kiro.",
    );
  });
});
