import { describe, expect, it } from "vite-plus/test";

import type { HarnessCatalog } from "~/api/types";
import {
  buildModelPickerItems,
  filterModelPickerItems,
  formatCreditMultiplier,
} from "~/features/composer/model-picker-items";
import { scoreModelPickerSearch } from "~/features/composer/model-picker-search";

function catalog(id: string, name: string, models: string[], available = true): HarnessCatalog {
  return {
    id,
    name,
    available,
    problem: available ? "" : "not installed",
    slashCommands: [],
    models: models.map((model, index) => ({
      id: model.toLowerCase().replaceAll(" ", "-"),
      name: model,
      isDefault: index === 0,
      creditMultiplier: 0,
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
