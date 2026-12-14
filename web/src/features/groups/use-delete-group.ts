import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { deleteGroup, describeError } from "~/api/client";
import { closeDeleteGroupDialog, useGroupDialogsStore } from "~/state/group-dialogs-store";
import { removeGroupFromStore } from "~/state/groups-store";

export function useDeleteGroup() {
  const navigate = useNavigate();
  const group = useGroupDialogsStore((state) => state.deleting);
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function confirm() {
    if (group === null) return;
    setDeleting(true);
    setError(null);
    try {
      await deleteGroup(group.id);
      removeGroupFromStore(group.id);
      closeDeleteGroupDialog();
      await navigate({ to: "/" });
    } catch (cause) {
      setError(describeError(cause, "Could not delete the group."));
    } finally {
      setDeleting(false);
    }
  }

  return {
    group,
    deleting,
    error,
    confirm: () => void confirm(),
    cancel: () => {
      setError(null);
      closeDeleteGroupDialog();
    },
  };
}
