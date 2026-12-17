import { describe, expect, it } from "vite-plus/test";

import type { ModelProvider } from "~/api/types";
import {
  detectProvider,
  emptyForm,
  formFor,
  isLocalEndpoint,
  withBaseUrl,
} from "~/features/harnesses/miko/endpoint-presets";

const deepseek: ModelProvider = {
  id: "deepseek",
  name: "DeepSeek",
  baseUrl: "https://api.deepseek.com",
  logo: "deepseek",
};

const providers: ModelProvider[] = [
  {
    id: "openrouter",
    name: "OpenRouter",
    baseUrl: "https://openrouter.ai/api/v1",
    logo: "openrouter",
  },
  deepseek,
];

describe("endpoint presets", () => {
  it("fills the name and base URL from a provider", () => {
    expect(formFor(deepseek)).toMatchObject({ provider: "deepseek", name: "DeepSeek" });
  });

  it("recognizes a provider by the host of a typed base URL", () => {
    expect(detectProvider(providers, "https://api.deepseek.com/v1")?.id).toBe("deepseek");
    expect(detectProvider(providers, "not a url")).toBeNull();
  });

  it("names a typed endpoint after the detected provider unless a name was typed", () => {
    const detected = withBaseUrl(emptyForm, "https://api.deepseek.com", providers);
    expect(detected).toMatchObject({ provider: "deepseek", name: "DeepSeek" });
    const named = withBaseUrl(
      { ...emptyForm, name: "Work" },
      "https://api.deepseek.com",
      providers,
    );
    expect(named.name).toBe("Work");
  });

  it("treats localhost as a local endpoint", () => {
    expect(isLocalEndpoint("http://127.0.0.1:1234/v1")).toBe(true);
    expect(isLocalEndpoint("https://api.deepseek.com")).toBe(false);
  });
});
