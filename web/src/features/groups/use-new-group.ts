import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { createGroup, describeError, sendGroupMessage } from "~/api/client";
import type { Bot } from "~/api/types";
import type { ComposerMessage } from "~/features/composer/use-composer-input";
import { useComposerInput } from "~/features/composer/use-composer-input";
import { hasValidMemberCount, maximumGroupMembers } from "~/features/groups/member-selection";
import { useBotsStore } from "~/state/bots-store";
import { upsertGroup } from "~/state/groups-store";
import { upsertItem } from "~/state/sessions-store";

export const newGroupPlaceholder = "Write the first message";

const escapeClearsAll = "escape-key";

export function useNewGroup() {
  const navigate = useNavigate();
  const allBots = useBotsStore((state) => state.bots);
  const bots = allBots.filter((bot) => !bot.hidden);
  const [members, setMembers] = useState<Bot[]>([]);
  const [error, setError] = useState<string | null>(null);
  const ready = hasValidMemberCount(members.map((bot) => bot.id));

  async function submit(message: ComposerMessage): Promise<boolean> {
    if (!ready) {
      setError("Pick at least 2 bots first.");
      return false;
    }
    setError(null);
    try {
      const group = await createGroup({ name: "", botIds: members.map((bot) => bot.id) });
      upsertGroup(group);
      upsertItem(await sendGroupMessage(group.id, message.text, message.attachmentIds));
      await navigate({ to: "/groups/$groupId", params: { groupId: group.id } });
      return true;
    } catch (cause) {
      setError(describeError(cause, "Could not start the group."));
      return false;
    }
  }

  const input = useComposerInput({
    sessionId: null,
    initialContent: null,
    slashCommands: [],
    historyEntries: [],
    blocked: !ready,
    onSubmit: submit,
    onRunCommand: async () => false,
    onError: setError,
    placeholder: newGroupPlaceholder,
  });

  return {
    available: bots.filter((bot) => !members.some((member) => member.id === bot.id)),
    members,
    changeMembers: (next: Bot[], reason: string) => {
      if (reason === escapeClearsAll) return;
      setMembers(next.slice(0, maximumGroupMembers));
    },
    ready,
    error,
    input,
  };
}
