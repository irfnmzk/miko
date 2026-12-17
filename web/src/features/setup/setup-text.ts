import type { Setup } from "~/api/types";

export function signInText(setup: Setup): string {
  if (setup.agent.signedIn) {
    return setup.agent.account ? `Signed in as ${setup.agent.account}.` : "Signed in.";
  }
  if (!setup.agent.installed) return "Once it's installed, sign in here.";
  return "Run this in a terminal and finish the sign-in in your browser.";
}
