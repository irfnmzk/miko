import { describeError, pairThisDevice, readAuthStatus } from "~/api/client";
import { deviceName, pairingCodeFrom } from "~/features/auth/pairing-text";
import { isDesktopWindow } from "~/features/desktop/desktop-bridge";
import { askWhereMikoRuns, markSignedIn, markSignedOut, showUnreachable } from "~/state/auth-store";

function takeCodeFromAddress(): string | null {
  const code = pairingCodeFrom(location.hash);
  if (code !== null || location.pathname === "/pair") history.replaceState(null, "", "/");
  return code;
}

export async function pairWithCode(code: string): Promise<void> {
  try {
    await pairThisDevice(code, deviceName(navigator.userAgent, isDesktopWindow()));
    markSignedIn();
  } catch (error) {
    markSignedOut(describeError(error, "miko could not sign this device in."));
  }
}

export async function signInOnOpen(): Promise<void> {
  const code = takeCodeFromAddress();
  try {
    const status = await readAuthStatus();
    if (status.desktopSetup && status.unreachable) {
      showUnreachable(status.unreachable);
      return;
    }
    if (status.desktopSetup) {
      askWhereMikoRuns();
      return;
    }
    if (status.signedIn) {
      markSignedIn();
      return;
    }
  } catch (error) {
    markSignedOut(describeError(error, "miko is not answering."));
    return;
  }
  if (code === null) {
    markSignedOut();
    return;
  }
  await pairWithCode(code);
}
