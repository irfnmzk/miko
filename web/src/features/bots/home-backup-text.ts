import type { BotSave } from "~/api/types";
import { formatBytes } from "~/lib/byte-size";

export function homeStorageText(save: BotSave): string {
  return save.savedAt === "" ? "Not saved yet" : formatBytes(save.bytes);
}
