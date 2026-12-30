import { beforeEach, describe, expect, it, vi } from "vite-plus/test";

const sharing = vi.hoisted(() => ({ share: vi.fn() }));

vi.mock("react-native", () => ({ Share: { share: sharing.share } }));

import { appPairingLink } from "~/features/auth/pairing-text";

import { inviteFrom } from "@/workspaces/pairing-link";

import { pairingShareText, sharePairingCode } from "./pairing-share";

const server = "https://workspace.example.test";
const pairing = {
  code: "mock-pairing-code-1234",
  expiresAt: "2030-01-01T00:00:00Z",
};

describe("pairing sharing", () => {
  beforeEach(() => sharing.share.mockReset());

  it("includes a complete pairing link in the shared text", () => {
    const link = appPairingLink(server, pairing.code);
    const text = pairingShareText(server, pairing);

    expect(text).toContain(link);
    expect(inviteFrom(link)).toEqual({ server, code: pairing.code });
    expect(sharing.share).not.toHaveBeenCalled();
  });

  it("passes the complete pairing text to the native share sheet", async () => {
    sharing.share.mockResolvedValue(undefined);
    const text = pairingShareText(server, pairing);

    await sharePairingCode(server, pairing);

    expect(sharing.share).toHaveBeenCalledOnce();
    expect(sharing.share).toHaveBeenCalledWith({ message: text });
  });
});
