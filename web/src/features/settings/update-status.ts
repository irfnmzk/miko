import type { AvailableUpdate } from "~/state/device-store";

export type UpdateAction = "update" | "download" | "none";

export interface UpdateStatus {
  title: string;
  detail: string | null;
  action: UpdateAction;
  actionLabel: string;
  link: string;
}

export function updateStatus(update: AvailableUpdate): UpdateStatus {
  const link = update.download ?? update.page;
  if (update.updating) {
    return {
      title: `Updating to miko ${update.version}…`,
      detail: null,
      action: "none",
      actionLabel: "",
      link,
    };
  }
  const title = `miko ${update.version} is available`;
  if (update.updatedBy === "app") {
    const detail = update.problem ? `Couldn't update: ${update.problem}` : null;
    return {
      title,
      detail,
      action: "update",
      actionLabel: update.problem ? "Try again" : "Update",
      link,
    };
  }
  if (update.updatedBy === "system") {
    return {
      title,
      detail: "Install it from your system's software updates.",
      action: "none",
      actionLabel: "",
      link,
    };
  }
  return { title, detail: null, action: "download", actionLabel: "Download", link };
}
