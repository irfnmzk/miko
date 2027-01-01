import { useCallback, useEffect, useRef, useState } from "react";

import type { Bot, Member } from "~/api/types";

import { describeError } from "@/api/connection";
import { getMe, listMembers, updateBot } from "@/api/endpoints";
import { upsertBot } from "@/live/live-store";
import { useConnection } from "@/workspaces/server-context";

export interface Sharing {
  shareWith: string[];
  shareWithAll: boolean;
}

export function useBotSharing(bot: Bot, myId: string, owner: boolean) {
  const connection = useConnection();
  const [members, setMembers] = useState<Member[] | null>(null);
  const [membersError, setMembersError] = useState("");
  const [sharingError, setSharingError] = useState("");
  const [failedChange, setFailedChange] = useState<Sharing | null>(null);
  const [draft, setDraft] = useState<Sharing | null>(null);
  const [saving, setSaving] = useState(false);
  const membersRequest = useRef(0);
  const savingRef = useRef(false);

  const loadMembers = useCallback(() => {
    membersRequest.current += 1;
    const request = membersRequest.current;
    setMembers(null);
    setMembersError("");
    void getMe(connection)
      .then(async (me) => (me.hosting.members ? listMembers(connection) : []))
      .then((loaded) => {
        if (request !== membersRequest.current) return;
        setMembers(loaded.filter((member) => member.id !== myId));
      })
      .catch((failure: unknown) => {
        if (request !== membersRequest.current) return;
        setMembersError(describeError(failure, "Couldn't load members."));
      });
  }, [connection, myId]);

  useEffect(() => {
    if (!owner) return undefined;
    let active = true;
    void Promise.resolve().then(() => {
      if (active) loadMembers();
    });
    return () => {
      active = false;
      membersRequest.current += 1;
    };
  }, [loadMembers, owner]);

  const save = useCallback(
    (next: Sharing) => {
      if (savingRef.current) return;
      savingRef.current = true;
      setSaving(true);
      setSharingError("");
      setFailedChange(null);
      setDraft(next);
      void updateBot(connection, bot.id, next)
        .then((updated) => {
          upsertBot(connection.server, updated);
          setDraft(null);
        })
        .catch((failure: unknown) => {
          setDraft(null);
          setFailedChange(next);
          setSharingError(describeError(failure, "Couldn't update sharing."));
        })
        .finally(() => {
          savingRef.current = false;
          setSaving(false);
        });
    },
    [bot.id, connection],
  );

  const stored: Sharing = { shareWith: bot.sharedWith ?? [], shareWithAll: bot.sharedWithAll };
  const value = draft ?? stored;

  return {
    members: members ?? [],
    shown: members === null || members.length > 0 || membersError !== "",
    loading: members === null && membersError === "",
    membersError,
    sharingError,
    unavailable: bot.computer === "pc",
    saving,
    everyone: value.shareWithAll,
    sharedWith: value.shareWith,
    retryMembers: loadMembers,
    retrySharing: () => {
      if (failedChange !== null) save(failedChange);
    },
    setEveryone: (everyone: boolean) =>
      save({ shareWith: value.shareWith, shareWithAll: everyone }),
    change: save,
  };
}
