import { useEffect, useState } from "react";

import type { Bot, Member } from "~/api/types";

import { describeError } from "@/api/connection";
import { getMe, listMembers, updateBot } from "@/api/endpoints";
import { upsertBot } from "@/live/live-store";
import { useLatestSave } from "@/ui/use-latest-save";
import { useConnection } from "@/workspaces/server-context";

interface Sharing {
  shareWith: string[];
  shareWithAll: boolean;
}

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

  async function save(next: Sharing): Promise<void> {
    setError("");
    try {
      upsertBot(connection.server, await updateBot(connection, bot.id, next));
    } catch (failure) {
      setError(describeError(failure, "Couldn't update sharing."));
    }
  }

  const stored: Sharing = { shareWith: bot.sharedWith ?? [], shareWithAll: bot.sharedWithAll };
  const sharing = useLatestSave(stored, save);
  const { shareWith, shareWithAll } = sharing.value;

  function toggleMember(memberId: string): void {
    const next = shareWith.includes(memberId)
      ? shareWith.filter((id) => id !== memberId)
      : [...shareWith, memberId];
    void sharing.change({ shareWith: next, shareWithAll });
  }

  return {
    members: members ?? [],
    shown: members !== null && members.length > 0,
    unavailable: bot.computer === "pc",
    everyone: shareWithAll,
    sharedWith: shareWith,
    error,
    setEveryone: (everyone: boolean) => void sharing.change({ shareWith, shareWithAll: everyone }),
    toggleMember,
  };
}
