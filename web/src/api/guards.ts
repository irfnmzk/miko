import type { Event, Message, Session } from "~/api/types";

type UnknownRecord = Record<string, unknown>;

function isRecord(value: unknown): value is UnknownRecord {
  return typeof value === "object" && value !== null;
}

function hasStrings(record: UnknownRecord, keys: string[]): boolean {
  return keys.every((key) => typeof record[key] === "string");
}

export function isSession(value: unknown): value is Session {
  if (!isRecord(value)) return false;
  const stringKeys = ["id", "title", "location", "cwd", "createdAt", "updatedAt"];
  return hasStrings(value, stringKeys) && typeof value.running === "boolean";
}

export function isMessage(value: unknown): value is Message {
  if (!isRecord(value)) return false;
  return hasStrings(value, ["id", "sessionId", "role", "text", "createdAt"]);
}

export function isEvent(value: unknown): value is Event {
  if (!isRecord(value)) return false;
  return hasStrings(value, ["type", "sessionId"]);
}

export function isSessionList(value: unknown): value is Session[] {
  return Array.isArray(value) && value.every(isSession);
}

export function isMessageList(value: unknown): value is Message[] {
  return Array.isArray(value) && value.every(isMessage);
}
