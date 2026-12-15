import { signInState } from "~/api/client";
import type { Connection, ConnectResponse } from "~/api/types";
import { SignInFailed, SignInFinished } from "~/api/types";

const pollEveryMilliseconds = 1500;
const giveUpAfterMilliseconds = 11 * 60 * 1000;

export class SignInError extends Error {}

function pause(milliseconds: number): Promise<void> {
  return new Promise((resolve) => window.setTimeout(resolve, milliseconds));
}

export function openSignInTab(): Window | null {
  return window.open("about:blank", "_blank");
}

export function sendTabTo(tab: Window | null, url: string) {
  if (tab === null || tab.closed) {
    window.open(url, "_blank", "noopener");
    return;
  }
  tab.opener = null;
  tab.location.href = url;
}

export async function waitForSignIn(
  signInId: string,
  isCancelled: () => boolean,
  deadline = Date.now() + giveUpAfterMilliseconds,
): Promise<Connection | null> {
  if (isCancelled() || Date.now() > deadline) return null;
  await pause(pollEveryMilliseconds);
  const state = await signInState(signInId);
  if (state.status === SignInFinished) return state.connection ?? null;
  if (state.status === SignInFailed) throw new SignInError(state.error ?? "Sign-in failed.");
  return waitForSignIn(signInId, isCancelled, deadline);
}

export function finishedAtOnce(response: ConnectResponse): boolean {
  return response.authorizeUrl === undefined || response.authorizeUrl === "";
}
