import { describe, expect, it } from "vite-plus/test";

import type { ModelEndpoint } from "~/api/types";
import { endpointLine } from "~/features/harnesses/miko/endpoint-text";

const endpoint: ModelEndpoint = {
  id: "open",
  name: "OpenRouter",
  baseUrl: "https://openrouter.ai/api/v1",
  provider: "openrouter",
  logo: "openrouter",
  hasKey: true,
  modelCount: 320,
  pinnedCount: 2,
  checkedAt: "",
  problem: "",
};

describe("endpointLine", () => {
  it("names the host, the model count and the pinned models", () => {
    expect(endpointLine(endpoint)).toBe("openrouter.ai · 320 models · 2 in the picker");
  });

  it("shows the last problem instead of counts", () => {
    expect(endpointLine({ ...endpoint, problem: "endpoint answered 401" })).toBe(
      "openrouter.ai · endpoint answered 401",
    );
  });
});
