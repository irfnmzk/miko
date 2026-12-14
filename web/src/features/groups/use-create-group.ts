import { useNavigate } from "@tanstack/react-router";
import { type FormEvent, useState } from "react";

import { createGroup, describeError } from "~/api/client";
import { hasValidMemberCount, toggleMember } from "~/features/groups/member-selection";
import { useBotsStore } from "~/state/bots-store";
import { closeCreateGroupDialog } from "~/state/group-dialogs-store";
import { upsertGroup } from "~/state/groups-store";

export function useCreateGroup() {
  const navigate = useNavigate();
  const bots = useBotsStore((state) => state.bots);
  const [name, setName] = useState("");
  const [selected, setSelected] = useState<string[]>([]);
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const canCreate = hasValidMemberCount(selected) && !creating;

  async function create() {
    if (!canCreate) return;
    setCreating(true);
    setError(null);
    try {
      const group = await createGroup({ name: name.trim(), botIds: selected });
      upsertGroup(group);
      closeCreateGroupDialog();
      await navigate({ to: "/groups/$groupId", params: { groupId: group.id } });
    } catch (cause) {
      setError(describeError(cause, "Could not create the group."));
    } finally {
      setCreating(false);
    }
  }

  return {
    bots,
    name,
    setName,
    selected,
    toggle: (botId: string) => setSelected((current) => toggleMember(current, botId)),
    creating,
    canCreate,
    error,
    submit: (event: FormEvent) => {
      event.preventDefault();
      void create();
    },
  };
}
