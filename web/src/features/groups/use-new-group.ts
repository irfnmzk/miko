import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { createGroup, describeError, sendGroupMessage } from "~/api/client";
import type { ComposerMessage } from "~/features/composer/use-composer-input";
import { useComposerInput } from "~/features/composer/use-composer-input";
import { hasValidParticipants, newGroupHint } from "~/features/groups/member-selection";
import {
  type Recipient,
  botRecipient,
  personRecipient,
  recipientIds,
  withinBotLimit,
} from "~/features/groups/recipients";
import { otherMembers } from "~/features/members/member-names";
import { useOwnBots } from "~/features/members/use-own-bots";
import { upsertGroup } from "~/state/groups-store";
import { useMyId } from "~/state/me-store";
import { useMembersStore } from "~/state/members-store";
import { upsertItem } from "~/state/sessions-store";

export const newGroupPlaceholder = "Write the first message";

const escapeClearsAll = "escape-key";

export function useNewGroup() {
  const navigate = useNavigate();
  const myId = useMyId();
  const bots = useOwnBots().filter((bot) => !bot.hidden);
  const people = otherMembers(
    useMembersStore((state) => state.members),
    myId,
  );
  const [chosen, setChosen] = useState<Recipient[]>([]);
  const [error, setError] = useState<string | null>(null);
  const ids = recipientIds(chosen);
  const ready = hasValidParticipants(ids.botIds.length, ids.peopleIds.length + 1);
  const hint = newGroupHint(ids.botIds.length, ids.peopleIds.length);
  const options = [...bots.map(botRecipient), ...people.map(personRecipient)];

  async function submit(message: ComposerMessage): Promise<boolean> {
    if (!ready) {
      setError(hint);
      return false;
    }
    setError(null);
    try {
      const group = await createGroup({ name: "", ...ids });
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
    options: options.filter((option) => !chosen.some((each) => each.id === option.id)),
    chosen,
    changeChosen: (next: Recipient[], reason: string) => {
      if (reason === escapeClearsAll) return;
      setChosen(withinBotLimit(next));
    },
    hint,
    ready,
    error,
    input,
  };
}
