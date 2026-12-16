import type { Secret, SecretField, SecretUse } from "~/api/types";
import { SecretAutomatic, SecretRejected, SecretUseSignIn } from "~/api/types";

const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;

export function agoText(timestamp: string, now: number): string {
  const elapsed = now - Date.parse(timestamp);
  if (timestamp === "" || Number.isNaN(elapsed)) return "";
  if (elapsed < minute) return "just now";
  if (elapsed < hour) return `${Math.floor(elapsed / minute)} min ago`;
  if (elapsed < day) return `${Math.floor(elapsed / hour)} h ago`;
  if (elapsed < 2 * day) return "yesterday";
  return `${Math.floor(elapsed / day)} days ago`;
}

export function fieldLabel(field: SecretField): string {
  return field.file ? `${field.name} (file)` : field.name;
}

export function fieldsText(fields: readonly SecretField[]): string {
  return fields.map(fieldLabel).join(", ");
}

export function lastUsedText(
  secret: Secret,
  botNames: ReadonlyMap<string, string>,
  now: number,
): string {
  if (secret.lastUsedAt === "") return "Never used";
  const bot = botNames.get(secret.lastUsedBy) ?? "A removed bot";
  return `Used by ${bot} ${agoText(secret.lastUsedAt, now)}`;
}

export function useKindText(use: SecretUse): string {
  return use.kind === SecretUseSignIn ? "signed in with" : "used";
}

export function approvalText(use: SecretUse): string {
  if (use.approval === SecretAutomatic) return "Automatic";
  if (use.approval === SecretRejected) return "Rejected";
  return "Approved";
}

export function activityText(use: SecretUse, botNames: ReadonlyMap<string, string>): string {
  const bot = botNames.get(use.botId) ?? "A removed bot";
  return `${bot} ${useKindText(use)} ${use.secretName}`;
}
