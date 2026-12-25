import { useEffect, useState } from "react";

import type { Bot, Member } from "~/api/types";

import { describeError } from "@/api/connection";
import { getMe, listMembers, updateBot } from "@/api/endpoints";
import { upsertBot } from "@/live/live-store";
import { useConnection } from "@/workspaces/server-context";

export function useBotSharing(bot: Bot, myId: string, owner: boolean) {
  const connection = useConnection();
  const [members, setMembers] = useState<Member[] | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!owner) return undefined;
    let current = true;
    getMe(connection)
      .then(async (me) => (me.hosting.members ? listMembers(connection) : []))
      .then((loaded) => {
        if (current) setMembers(loaded.filter((member) => member.id !== myId));
      })
      .catch((failure: unknown) => {
        if (current) setError(describeError(failure, "Couldn't load members."));
      });
    return () => {
      current = false;
    };
  }, [connection, myId, owner]);

  async function save(shareWith: string[], shareWithAll: boolean): Promise<void> {
    setError("");
    try {
      const updated = await updateBot(connection, bot.id, { shareWith, shareWithAll });
      upsertBot(connection.server, updated);
    } catch (failure) {
      setError(describeError(failure, "Couldn't update sharing."));
    }
  }

  function toggleMember(memberId: string): void {
    const current = bot.sharedWith ?? [];
    const next = current.includes(memberId)
      ? current.filter((id) => id !== memberId)
      : [...current, memberId];
    void save(next, bot.sharedWithAll);
  }

  return {
    members: members ?? [],
    shown: members !== null && members.length > 0,
    unavailable: bot.computer === "pc",
    error,
    setEveryone: (everyone: boolean) => void save(bot.sharedWith ?? [], everyone),
    toggleMember,
  };
}
