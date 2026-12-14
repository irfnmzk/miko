import { type FormEvent, useState } from "react";

import { describeError, updateGroup } from "~/api/client";
import type { Group } from "~/api/types";
import { closeRenameGroupDialog } from "~/state/group-dialogs-store";
import { upsertGroup } from "~/state/groups-store";

export function useRenameGroup(group: Group) {
  const [name, setName] = useState(group.name);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const trimmed = name.trim();
  const canSave = trimmed.length > 0 && !saving;

  async function rename() {
    setSaving(true);
    setError(null);
    try {
      upsertGroup(await updateGroup(group.id, { name: trimmed }));
      closeRenameGroupDialog();
    } catch (cause) {
      setError(describeError(cause, "Could not rename the group."));
    } finally {
      setSaving(false);
    }
  }

  return {
    name,
    setName,
    canSave,
    error,
    submit: (event: FormEvent) => {
      event.preventDefault();
      if (canSave) void rename();
    },
  };
}
