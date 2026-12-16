import { useCallback, useEffect, useState } from "react";

import type { AuthSession, PairingCode } from "~/api/types";
import { describeError, listAuthSessions, makePairingCode, revokeAuthSession } from "~/api/client";
import { markSignedOut } from "~/state/auth-store";

const listFailed = "Could not list the signed-in devices.";

export function useDevices() {
  const [sessions, setSessions] = useState<AuthSession[] | null>(null);
  const [pairing, setPairing] = useState<PairingCode | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [readAt, setReadAt] = useState(0);

  const reload = useCallback(async () => {
    try {
      const listed = await listAuthSessions();
      setSessions(listed);
      setReadAt(Date.now());
    } catch (failure) {
      setError(describeError(failure, listFailed));
    }
  }, []);

  useEffect(() => {
    let current = true;
    listAuthSessions()
      .then((listed) => {
        if (!current) return;
        setSessions(listed);
        setReadAt(Date.now());
      })
      .catch((failure: unknown) => {
        if (current) setError(describeError(failure, listFailed));
      });
    return () => {
      current = false;
    };
  }, []);

  async function pairAnother() {
    setBusy(true);
    setError("");
    try {
      setPairing(await makePairingCode());
    } catch (failure) {
      setError(describeError(failure, "Could not make a pairing link."));
    }
    setBusy(false);
  }

  async function revoke(session: AuthSession) {
    setBusy(true);
    setError("");
    try {
      await revokeAuthSession(session.id);
      if (session.current) {
        markSignedOut();
        return;
      }
      await reload();
    } catch (failure) {
      setError(describeError(failure, "Could not sign that device out."));
    }
    setBusy(false);
  }

  return {
    sessions,
    readAt,
    pairing,
    busy,
    error,
    pairAnother,
    revoke,
    closePairing: () => setPairing(null),
  };
}
