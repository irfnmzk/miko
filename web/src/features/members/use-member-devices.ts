import { useEffect, useState } from "react";

import { describeError, listMemberDevices, revokeAuthSession } from "~/api/client";
import type { AuthSession, Member } from "~/api/types";

const listFailed = "Could not list their devices.";

export function useMemberDevices(member: Member) {
  const [devices, setDevices] = useState<AuthSession[] | null>(null);
  const [readAt, setReadAt] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let current = true;
    listMemberDevices(member.id)
      .then((listed) => {
        if (!current) return;
        setDevices(listed);
        setReadAt(Date.now());
      })
      .catch((failure: unknown) => {
        if (current) setError(describeError(failure, listFailed));
      });
    return () => {
      current = false;
    };
  }, [member.id]);

  async function revoke(device: AuthSession) {
    setBusy(true);
    setError("");
    try {
      await revokeAuthSession(device.id);
      setDevices((listed) => listed?.filter((each) => each.id !== device.id) ?? null);
    } catch (failure) {
      setError(describeError(failure, "Could not sign that device out."));
    }
    setBusy(false);
  }

  return { devices, readAt, busy, error, revoke: (device: AuthSession) => void revoke(device) };
}
