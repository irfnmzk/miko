import { useState } from "react";

import { describeError } from "@/api/connection";
import { pairWith } from "@/api/pair";
import { inviteFrom, reachableFromApp, serverName } from "@/workspaces/pairing-link";
import { rememberWorkspace } from "@/workspaces/workspaces-store";

export function addProblem(text: string): string | null {
  const invite = inviteFrom(text);
  if (invite === null) return "That isn't a miko pairing link.";
  if (!reachableFromApp(invite.server, __DEV__)) {
    return "The app reaches servers over https, over Tailscale by name (….ts.net), or on the local network.";
  }
  return null;
}

export function useAddWorkspace(onOpened: () => void) {
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState("");
  const [error, setError] = useState("");

  async function add(text: string): Promise<void> {
    const problem = addProblem(text);
    const invite = inviteFrom(text);
    if (problem !== null || invite === null) {
      setError(problem ?? "That isn't a miko pairing link.");
      return;
    }
    setBusy(true);
    setError("");
    setStatus(`Pairing with ${serverName(invite.server)}…`);
    try {
      const token = await pairWith(invite);
      await rememberWorkspace(invite.server, token);
      setStatus("");
      onOpened();
    } catch (failure) {
      setStatus("");
      setError(
        `${describeError(failure, "Couldn't pair.")} Check that this phone and the PC are on the same network, or that Tailscale is on for both.`,
      );
    } finally {
      setBusy(false);
    }
  }

  return { add, busy, status, error };
}
