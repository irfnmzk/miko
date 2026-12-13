import type { Event, FolderListing, Message, Project, Session } from "~/api/types";

type UnknownRecord = Record<string, unknown>;

function isRecord(value: unknown): value is UnknownRecord {
  return typeof value === "object" && value !== null;
}

function hasStrings(record: UnknownRecord, keys: string[]): boolean {
  return keys.every((key) => typeof record[key] === "string");
}

function hasBooleans(record: UnknownRecord, keys: string[]): boolean {
  return keys.every((key) => typeof record[key] === "boolean");
}

export function isSession(value: unknown): value is Session {
  if (!isRecord(value)) return false;
  const stringKeys = [
    "id",
    "title",
    "location",
    "cwd",
    "projectId",
    "branch",
    "baseBranch",
    "createdAt",
    "updatedAt",
  ];
  return hasStrings(value, stringKeys) && hasBooleans(value, ["running"]);
}

export function isMessage(value: unknown): value is Message {
  if (!isRecord(value)) return false;
  return hasStrings(value, ["id", "sessionId", "role", "text", "createdAt"]);
}

export function isProject(value: unknown): value is Project {
  if (!isRecord(value)) return false;
  const stringKeys = ["id", "name", "path", "currentBranch", "createdAt"];
  return (
    hasStrings(value, stringKeys) &&
    hasBooleans(value, ["isRepository", "hasCommits"]) &&
    typeof value.sessionCount === "number"
  );
}

function isFolder(value: unknown): boolean {
  if (!isRecord(value)) return false;
  return hasStrings(value, ["name", "path"]) && hasBooleans(value, ["isRepository"]);
}

export function isFolderListing(value: unknown): value is FolderListing {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["path", "parent"]) &&
    Array.isArray(value.folders) &&
    value.folders.every(isFolder)
  );
}

export function isEvent(value: unknown): value is Event {
  if (!isRecord(value)) return false;
  return hasStrings(value, ["type"]);
}

export function isSessionList(value: unknown): value is Session[] {
  return Array.isArray(value) && value.every(isSession);
}

export function isMessageList(value: unknown): value is Message[] {
  return Array.isArray(value) && value.every(isMessage);
}

export function isProjectList(value: unknown): value is Project[] {
  return Array.isArray(value) && value.every(isProject);
}
