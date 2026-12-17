import { describe, expect, it } from "vite-plus/test";

import type { EndpointModel } from "~/api/types";
import {
  addedModels,
  formatDollars,
  modelDetailLine,
  pageOf,
  searchModels,
} from "~/features/harnesses/miko/model-filter";

function model(overrides: Partial<EndpointModel>): EndpointModel {
  return {
    endpointId: "open",
    endpointName: "OpenRouter",
    modelId: "acme/model",
    selectionId: "open/acme/model",
    name: "Model",
    vendor: "acme",
    contextLength: 0,
    inputPerMillion: 0,
    outputPerMillion: 0,
    tools: true,
    images: false,
    pinned: false,
    logo: "",
    ...overrides,
  };
}

const models = [
  model({ modelId: "qwen/coder", name: "Qwen Coder", vendor: "qwen", pinned: true }),
  model({ modelId: "anthropic/claude", name: "Claude Sonnet", vendor: "anthropic" }),
  model({ modelId: "qwen/chat", name: "Qwen Chat", vendor: "qwen", tools: false }),
];

describe("searchModels", () => {
  it("leaves out models that cannot call tools and sorts by name", () => {
    expect(searchModels(models, "").map((each) => each.name)).toEqual([
      "Claude Sonnet",
      "Qwen Coder",
    ]);
  });

  it("matches every word anywhere in the model", () => {
    expect(searchModels(models, "anthropic sonnet").map((each) => each.name)).toEqual([
      "Claude Sonnet",
    ]);
  });
});

describe("addedModels", () => {
  it("lists only the models added to the picker", () => {
    expect(addedModels(models).map((each) => each.name)).toEqual(["Qwen Coder"]);
  });
});

describe("pageOf", () => {
  const many = Array.from({ length: 60 }, (_, index) => model({ modelId: `m/${index}` }));

  it("shows 25 models a page with their range", () => {
    const second = pageOf(many, 2);
    expect(second.models).toHaveLength(25);
    expect(second.label).toBe("26–50 of 60");
    expect(second.pageCount).toBe(3);
  });

  it("keeps the page inside the list", () => {
    expect(pageOf(many, 9).page).toBe(3);
    expect(pageOf([], 1).label).toBe("");
  });
});

describe("model text", () => {
  it("shows the vendor and context only", () => {
    expect(modelDetailLine(model({ contextLength: 200000, inputPerMillion: 3 }))).toBe(
      "acme · 200K context",
    );
  });

  it("shows tiny spend without rounding it to zero", () => {
    expect(formatDollars(0.004)).toBe("<$0.01");
  });
});
