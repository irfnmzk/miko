import type {
  Group,
  Attachment,
  Bot,
  Event,
  FileContent,
  FileEntry,
  FileIndex,
  FileListing,
  FolderListing,
  HarnessCatalog,
  HarnessChoice,
  HarnessModel,
  HarnessOption,
  Item,
  Job,
  Project,
  Routine,
  SaveFileConflict,
  Session,
  SessionDiff,
  Terminal,
  TerminalControl,
} from "~/api/types";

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

export function isItem(value: unknown): value is Item {
  if (!isRecord(value)) return false;
  const stringKeys = ["id", "sessionId", "kind", "role", "text", "createdAt", "updatedAt"];
  return hasStrings(value, stringKeys);
}

export function isAttachment(value: unknown): value is Attachment {
  if (!isRecord(value)) return false;
  return hasStrings(value, ["id", "name", "mimeType"]) && typeof value.size === "number";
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

export function isItemList(value: unknown): value is Item[] {
  return Array.isArray(value) && value.every(isItem);
}

export function isProjectList(value: unknown): value is Project[] {
  return Array.isArray(value) && value.every(isProject);
}

export function isSessionDiff(value: unknown): value is SessionDiff {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["scope", "baseRef", "patch"]) &&
    hasBooleans(value, ["isRepository", "truncated"])
  );
}

function isFileEntry(value: unknown): value is FileEntry {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["name", "path"]) &&
    hasBooleans(value, ["isDirectory"]) &&
    typeof value.size === "number"
  );
}

export function isFileListing(value: unknown): value is FileListing {
  if (!isRecord(value)) return false;
  return (
    typeof value.path === "string" &&
    Array.isArray(value.entries) &&
    value.entries.every(isFileEntry)
  );
}

export function isFileContent(value: unknown): value is FileContent {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["path", "content", "revision"]) &&
    hasBooleans(value, ["editable"]) &&
    typeof value.size === "number"
  );
}

export function isSaveFileConflict(value: unknown): value is SaveFileConflict {
  if (!isRecord(value)) return false;
  return typeof value.error === "string" && isFileContent(value.current);
}

export function isFileIndex(value: unknown): value is FileIndex {
  if (!isRecord(value)) return false;
  return Array.isArray(value.paths) && value.paths.every((path) => typeof path === "string");
}

export function isTerminal(value: unknown): value is Terminal {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["id", "sessionId", "title", "createdAt"]) &&
    hasBooleans(value, ["running"]) &&
    typeof value.exitCode === "number"
  );
}

export function isTerminalList(value: unknown): value is Terminal[] {
  return Array.isArray(value) && value.every(isTerminal);
}

export function isTerminalControl(value: unknown): value is TerminalControl {
  if (!isRecord(value)) return false;
  const optionalNumbers = ["columns", "rows", "exitCode"];
  return (
    typeof value.type === "string" &&
    optionalNumbers.every((key) => value[key] === undefined || typeof value[key] === "number")
  );
}

function isHarnessChoice(value: unknown): value is HarnessChoice {
  if (!isRecord(value)) return false;
  return hasStrings(value, ["id", "label", "description"]) && hasBooleans(value, ["isDefault"]);
}

function isHarnessOption(value: unknown): value is HarnessOption {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["id", "label"]) &&
    Array.isArray(value.choices) &&
    value.choices.every(isHarnessChoice)
  );
}

function isHarnessModel(value: unknown): value is HarnessModel {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["id", "name"]) &&
    hasBooleans(value, ["isDefault"]) &&
    Array.isArray(value.options) &&
    value.options.every(isHarnessOption)
  );
}

function isSlashCommand(value: unknown): boolean {
  return isRecord(value) && hasStrings(value, ["name", "description"]);
}

function isHarnessCatalog(value: unknown): value is HarnessCatalog {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["id", "name", "problem"]) &&
    hasBooleans(value, ["available"]) &&
    Array.isArray(value.models) &&
    value.models.every(isHarnessModel) &&
    Array.isArray(value.slashCommands) &&
    value.slashCommands.every(isSlashCommand)
  );
}

export function isHarnessCatalogList(value: unknown): value is HarnessCatalog[] {
  return Array.isArray(value) && value.every(isHarnessCatalog);
}

export function isJob(value: unknown): value is Job {
  if (!isRecord(value)) return false;
  return hasStrings(value, ["text", "source", "createdAt"]) && typeof value.version === "number";
}

export function isBot(value: unknown): value is Bot {
  if (!isRecord(value)) return false;
  const stringKeys = [
    "id",
    "name",
    "label",
    "sessionId",
    "computer",
    "lastReply",
    "lastReplyAt",
    "createdAt",
    "updatedAt",
  ];
  return (
    hasStrings(value, stringKeys) &&
    hasBooleans(value, ["pinned", "hidden", "running"]) &&
    isJob(value.job) &&
    isRecord(value.picture) &&
    hasStrings(value.picture, ["shape", "eyes", "mouth", "color"])
  );
}

export function isBotList(value: unknown): value is Bot[] {
  return Array.isArray(value) && value.every(isBot);
}

function isStringList(value: unknown): value is string[] {
  return Array.isArray(value) && value.every((entry) => typeof entry === "string");
}

export function isGroup(value: unknown): value is Group {
  if (!isRecord(value)) return false;
  const stringKeys = ["id", "name", "sessionId", "createdAt", "updatedAt"];
  return (
    hasStrings(value, stringKeys) && isStringList(value.botIds) && isStringList(value.waitingBotIds)
  );
}

export function isGroupList(value: unknown): value is Group[] {
  return Array.isArray(value) && value.every(isGroup);
}

export function isRoutine(value: unknown): value is Routine {
  if (!isRecord(value)) return false;
  const stringKeys = ["id", "botId", "name", "instructions", "schedule", "nextRunAt"];
  return hasStrings(value, stringKeys) && hasBooleans(value, ["paused"]);
}

export function isRoutineList(value: unknown): value is Routine[] {
  return Array.isArray(value) && value.every(isRoutine);
}
