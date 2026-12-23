import { Platform } from "react-native";

import { isAppPairing } from "~/api/guards";
import type { PairRequest } from "~/api/types";

import { ApiError } from "@/api/connection";
import type { Invite } from "@/workspaces/pairing-link";

function deviceName(): string {
  if (Platform.OS === "ios") return "miko app on iOS";
  if (Platform.OS === "android") return "miko app on Android";
  return "miko app";
}

function errorOf(body: unknown): string | null {
  if (typeof body !== "object" || body === null || !("error" in body)) return null;
  return typeof body.error === "string" ? body.error : null;
}

export async function pairWith(invite: Invite): Promise<string> {
  const request: PairRequest = { code: invite.code, name: deviceName() };
  const response = await fetch(`${invite.server}/api/auth/pair`, {
    method: "POST",
    headers: { "Content-Type": "application/json", "Miko-Client": "app" },
    body: JSON.stringify(request),
  });
  const body: unknown = await response.json().catch(() => null);
  if (!response.ok) {
    throw new ApiError(response.status, errorOf(body) ?? `The server answered ${response.status}.`);
  }
  if (!isAppPairing(body))
    throw new ApiError(response.status, "This server is too old for the app.");
  return body.token;
}
