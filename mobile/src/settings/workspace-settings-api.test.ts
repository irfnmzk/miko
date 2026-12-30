import { afterEach, describe, expect, it, vi } from "vite-plus/test";

import { addStandalone } from "@/settings/workspace-settings-api";

afterEach(() => vi.unstubAllGlobals());

describe("addStandalone", () => {
  it("uses the standalone endpoint and rejects an unexpected response", async () => {
    let request: RequestInit | undefined;
    const fetchCall = vi.fn(async (_url: string, init?: RequestInit) => {
      request = init;
      return new Response("{}", {
        status: 201,
        headers: { "Content-Type": "application/json" },
      });
    });
    vi.stubGlobal("fetch", fetchCall);

    await expect(
      addStandalone({ server: "https://desk.example.test", token: "session" }, "sandbox"),
    ).rejects.toMatchObject({
      message: "Unexpected answer from /api/computers/standalone.",
    });

    expect(fetchCall).toHaveBeenCalledWith(
      "https://desk.example.test/api/computers/standalone",
      expect.objectContaining({ method: "POST" }),
    );
    expect(new Headers(request?.headers).get("Authorization")).toBe("Bearer session");
    expect(new Headers(request?.headers).get("Content-Type")).toBe("application/json");
    expect(request?.body).toBe(JSON.stringify({ name: "sandbox" }));
  });
});
