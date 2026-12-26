import { afterEach, describe, expect, it, vi } from "vite-plus/test";

import { ApiError, send } from "@/api/connection";

afterEach(() => vi.unstubAllGlobals());

describe("send", () => {
  it("keeps a server error code for follow-up actions", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(
        async () =>
          new Response(JSON.stringify({ error: "Bots are working.", code: "bots-working" }), {
            status: 409,
            headers: { "Content-Type": "application/json" },
          }),
      ),
    );

    await expect(
      send({ server: "https://miko.example", token: "token" }, "/api/computers/a"),
    ).rejects.toMatchObject({
      name: ApiError.name,
      status: 409,
      code: "bots-working",
    });
  });
});
