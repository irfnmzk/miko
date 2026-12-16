import { useEffect, useState } from "react";

import { describeError, makeInvite, makeSignInLink, renameWorkspace } from "~/api/client";
import type { Member, PairingCode } from "~/api/types";
import { possessive } from "~/features/members/member-names";
import { replaceMe, useMeStore } from "~/state/me-store";
import { useMembersStore } from "~/state/members-store";
import { refreshMembers } from "~/state/sync";

export interface ShownLink {
  pairing: PairingCode;
  message: string;
}

const inviteMessage =
  "Send this link to the person you're inviting. They pick their name when they open it.";

function reportRefreshFailure(error: unknown) {
  console.error("Could not list the workspace members.", error);
}

export function useMembersPage() {
  const workspaceName = useMeStore((state) => state.me?.workspaceName ?? "");
  const members = useMembersStore((state) => state.members);
  const [link, setLink] = useState<ShownLink | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    refreshMembers().catch(reportRefreshFailure);
  }, []);

  async function attempt(action: () => Promise<void>, fallback: string) {
    setBusy(true);
    setError("");
    try {
      await action();
    } catch (failure) {
      setError(describeError(failure, fallback));
    }
    setBusy(false);
  }

  function invite() {
    void attempt(async () => {
      setLink({ pairing: await makeInvite(), message: inviteMessage });
    }, "Could not make an invite link.");
  }

  function signInLink(member: Member) {
    void attempt(async () => {
      const pairing = await makeSignInLink(member.id);
      const message = `Open this on ${possessive(member.name)} new device to sign them in.`;
      setLink({ pairing, message });
    }, "Could not make a sign-in link.");
  }

  function renameTheWorkspace(name: string) {
    void attempt(async () => {
      replaceMe(await renameWorkspace(name));
    }, "Could not rename the workspace.");
  }

  return {
    workspaceName,
    members,
    link,
    busy,
    error,
    invite,
    signInLink,
    renameWorkspace: renameTheWorkspace,
    hideLink: () => setLink(null),
  };
}
