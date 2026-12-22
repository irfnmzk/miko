import { describe, expect, it } from "vite-plus/test";

import type { HarnessCatalog } from "~/api/types";
import {
  buildModelPickerItems,
  filterModelPickerItems,
  formatCreditMultiplier,
  unstarredModelItems,
} from "~/features/composer/model-picker-items";
import { scoreModelPickerSearch } from "~/features/composer/model-picker-search";

function catalog(id: string, name: string, models: string[], available = true): HarnessCatalog {
  return {
    id,
    name,
    costUnit: "credits",
    available,
    problem: available ? "" : "not installed",
    slashCommands: [],
    models: models.map((model, index) => ({
      id: model.toLowerCase().replaceAll(" ", "-"),
      name: model,
      isDefault: index === 0,
      creditMultiplier: 0,
      logo: "",
      images: false,
      options: [],
    })),
  };
}

const catalogs = [
  catalog("kiro", "Kiro", ["Claude Opus 5.5", "Claude Sonnet 5.5", "GPT 5.6 Sol"]),
  catalog("other", "Other", ["Other Model"]),
  catalog("broken", "Broken", ["Hidden Model"], false),
];
const items = buildModelPickerItems(catalogs);

function names(query: string, selectedHarnessId = "kiro", lockedHarnessId: string | null = null) {
  return filterModelPickerItems({ items, query, selectedHarnessId, lockedHarnessId }).map(
    (item) => item.name,
  );
}

describe("filterModelPickerItems", () => {
  it("lists the selected harness's models when not searching", () => {
    expect(names("")).toEqual(["Claude Opus 5.5", "Claude Sonnet 5.5", "GPT 5.6 Sol"]);
    expect(names("", "other")).toEqual(["Other Model"]);
  });

  it("leaves out harnesses that are not available", () => {
    expect(names("hidden")).toEqual([]);
  });

  it("searches every harness and ranks the closest match first", () => {
    expect(names("sonnet")).toEqual(["Claude Sonnet 5.5"]);
    expect(names("model")).toEqual(["Other Model"]);
    expect(names("claude")[0]).toBe("Claude Opus 5.5");
  });

  it("searches only the locked harness", () => {
    expect(names("model", "kiro", "kiro")).toEqual([]);
  });
});

describe("scoreModelPickerSearch", () => {
  it("ranks exact token matches ahead of fuzzier matches", () => {
    const model = { name: "Claude Opus 4.7", slug: "claude-opus-4.7", harnessName: "Kiro" };
    const exact = scoreModelPickerSearch(model, "kiro opus");
    const fuzzy = scoreModelPickerSearch(model, "kro ops");
    expect(exact).not.toBeNull();
    expect(fuzzy).not.toBeNull();
    expect(exact!).toBeLessThan(fuzzy!);
  });

  it("matches accents whether they are precomposed or decomposed", () => {
    const model = { name: "Café Pro", slug: "cafe", harnessName: "Kiro" };
    expect(scoreModelPickerSearch(model, "Café Pro")).not.toBeNull();
  });
});

describe("formatCreditMultiplier", () => {
  it("shows the multiplier with at most two decimals", () => {
    expect(formatCreditMultiplier(0.6)).toBe("0.6x");
    expect(formatCreditMultiplier(0.05)).toBe("0.05x");
    expect(formatCreditMultiplier(4.4)).toBe("4.4x");
    expect(formatCreditMultiplier(1)).toBe("1x");
  });

  it("shows nothing when the harness gives no multiplier", () => {
    expect(formatCreditMultiplier(0)).toBe("");
  });
});

describe("unstarredModelItems", () => {
  const endpointModel = {
    endpointId: "open",
    endpointName: "OpenRouter",
    modelId: "qwen/coder",
    selectionId: "open/qwen/coder",
    name: "Qwen Coder",
    vendor: "qwen",
    contextLength: 0,
    inputPerMillion: 0,
    outputPerMillion: 0,
    tools: true,
    images: false,
    pinned: false,
    logo: "",
  };
  const miko = catalog("miko", "miko", ["Starred Model"]);

  it("offers unstarred models only while searching", () => {
    const all = [...buildModelPickerItems([miko]), ...unstarredModelItems([endpointModel], [miko])];
    const search = (query: string) =>
      filterModelPickerItems({
        items: all,
        query,
        selectedHarnessId: "miko",
        lockedHarnessId: null,
      });
    expect(search("").map((item) => item.name)).toEqual(["Starred Model"]);
    expect(search("qwen").map((item) => item.name)).toEqual(["Qwen Coder"]);
  });

  it("leaves out models without tool calling", () => {
    expect(unstarredModelItems([{ ...endpointModel, tools: false }], [miko])).toEqual([]);
  });
});
