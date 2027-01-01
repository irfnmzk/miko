import { describe, expect, it, vi } from "vite-plus/test";

const requestJson = vi.hoisted(() => vi.fn());

vi.mock("@/api/connection", () => ({
  requestJson,
  jsonBody: vi.fn(),
  send: vi.fn(),
}));

import { getVault, listVaultActivity } from "@/api/endpoints";

const connection = { server: "https://desk.example.test", token: "session" };

describe("Vault activity endpoints", () => {
  it("requests only the initial five activity entries", () => {
    void getVault(connection);

    expect(requestJson).toHaveBeenCalledWith(
      connection,
      "/api/vault?activityLimit=5",
      expect.any(Function),
    );
  });

  it("requests the next activity page with its cursor", () => {
    void listVaultActivity(connection, "last-entry");

    expect(requestJson).toHaveBeenCalledWith(
      connection,
      "/api/vault/activity?before=last-entry",
      expect.any(Function),
    );
  });
});
