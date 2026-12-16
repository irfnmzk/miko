import { type FormEvent, useState } from "react";

import { connectToServer, describeError, runMikoHere } from "~/api/client";
import { pairingCodeFrom } from "~/features/auth/pairing-text";
import { pairWithCode } from "~/features/auth/sign-in";
import { showAuthProblem, useAuthStore } from "~/state/auth-store";

async function settle(choice: Promise<void>, fallback: string) {
  try {
    await choice;
  } catch (error) {
    showAuthProblem(describeError(error, fallback));
  }
}

export function useSignInForm() {
  const problem = useAuthStore((store) => store.problem);
  const desktopSetup = useAuthStore((store) => store.desktopSetup);
  const [link, setLink] = useState("");
  const [signingIn, setSigningIn] = useState(false);

  async function submit(event: FormEvent) {
    event.preventDefault();
    const code = pairingCodeFrom(link);
    if (code === null) {
      showAuthProblem("Paste the whole pairing link, or the code after code=.");
      return;
    }
    setSigningIn(true);
    if (desktopSetup) {
      await settle(connectToServer(link.trim()), "miko could not open that server.");
    } else {
      await pairWithCode(code);
    }
    setSigningIn(false);
  }

  async function runHere() {
    setSigningIn(true);
    await settle(runMikoHere(), "miko could not start on this computer.");
    setSigningIn(false);
  }

  return {
    link,
    setLink,
    signingIn,
    problem,
    desktopSetup,
    submit,
    runHere: () => void runHere(),
  };
}
