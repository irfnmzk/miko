import { useEffect, useState } from "react";

import { describeError, renameMe } from "~/api/client";
import { creditsLeft, creditsPercent, usageLines } from "~/features/members/limits-text";
import { replaceMe, useMeStore } from "~/state/me-store";
import { refreshMe, refreshMembers } from "~/state/sync";

function reportRefreshFailure(error: unknown) {
  console.error("Could not read your account.", error);
}

export function useAccount() {
  const me = useMeStore((state) => state.me);
  const [error, setError] = useState("");

  useEffect(() => {
    refreshMe().catch(reportRefreshFailure);
  }, []);

  async function rename(name: string) {
    setError("");
    try {
      replaceMe(await renameMe(name));
      await refreshMembers();
    } catch (failure) {
      setError(describeError(failure, "Could not change your name."));
    }
  }

  return {
    me,
    error,
    lines: me === null ? [] : usageLines(me.usage, me.limits),
    creditsPercent: me === null ? null : creditsPercent(me.usage, me.limits),
    creditsLeft: me === null ? null : creditsLeft(me.usage, me.limits),
    rename: (name: string) => void rename(name),
  };
}
