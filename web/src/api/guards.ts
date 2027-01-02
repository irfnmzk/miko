import type {
  AboutResponse,
  AgentAccount,
  AppPairing,
  Attachment,
  AuthSession,
  AuthStatus,
  Bot,
  BotPage,
  BotSecretAccess,
  BrowserTab,
  BrowserView,
  CLILimit,
  CLIStatus,
  Computer,
  ConnectResponse,
  Connection,
  ConnectionDetails,
  DollarSpending,
  EndpointModel,
  Event,
  HarnessCatalog,
  HarnessChoice,
  HarnessModel,
  HarnessOption,
  Hosting,
  ImageUpdate,
  Item,
  ItemPage,
  Job,
  Machine,
  MachineAccess,
  MachineCheck,
  Me,
  Member,
  MemberLimits,
  MemberUsage,
  ModelEndpoint,
  ModelProvider,
  PCJoin,
  PairingCode,
  ScreenTicket,
  Sharing,
  PushKey,
  PushNotice,
  PushTestResult,
  RemovedImages,
  Routine,
  ScanMachineResponse,
  Secret,
  SecretUse,
  SecretUsePage,
  Section,
  ServerCheck,
  Session,
  Setup,
  SignInState,
  StandaloneJoin,
  Task,
  Usage,
  Vault,
  Watcher,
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
  const stringKeys = ["id", "title", "location", "cwd", "createdAt", "updatedAt"];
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

export function isItemPage(value: unknown): value is ItemPage {
  return (
    isRecord(value) &&
    Array.isArray(value.items) &&
    value.items.every(isItem) &&
    typeof value.hasOlder === "boolean" &&
    typeof value.hasNewer === "boolean"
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
    hasStrings(value, ["id", "name", "costUnit", "problem"]) &&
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

export function isSection(value: unknown): value is Section {
  return isRecord(value) && hasStrings(value, ["id", "name", "createdAt"]);
}

export function isSectionList(value: unknown): value is Section[] {
  return Array.isArray(value) && value.every(isSection);
}

export function isRoutine(value: unknown): value is Routine {
  if (!isRecord(value)) return false;
  const stringKeys = ["id", "botId", "name", "instructions", "schedule", "nextRunAt"];
  return hasStrings(value, stringKeys) && hasBooleans(value, ["paused"]);
}

export function isRoutineList(value: unknown): value is Routine[] {
  return Array.isArray(value) && value.every(isRoutine);
}

function isTaskThread(value: unknown): boolean {
  if (value === undefined) return true;
  if (!isRecord(value)) return false;
  const stringKeys = ["id", "sessionId", "summary", "lastReply", "startedBy"];
  return hasStrings(value, stringKeys) && hasBooleans(value, ["cleaned"]);
}

export function isTask(value: unknown): value is Task {
  if (!isRecord(value)) return false;
  const stringKeys = ["id", "botId", "title", "notes", "state", "createdAt", "updatedAt"];
  return hasStrings(value, stringKeys) && isTaskThread(value.thread);
}

export function isTaskList(value: unknown): value is Task[] {
  return Array.isArray(value) && value.every(isTask);
}

export function isWatcher(value: unknown): value is Watcher {
  if (!isRecord(value)) return false;
  const stringKeys = [
    "id",
    "botId",
    "name",
    "tool",
    "instruction",
    "schedule",
    "pausedReason",
    "lastError",
    "lastCheckedAt",
    "nextCheckAt",
  ];
  return hasStrings(value, stringKeys) && hasBooleans(value, ["paused", "sleeping"]);
}

export function isWatcherList(value: unknown): value is Watcher[] {
  return Array.isArray(value) && value.every(isWatcher);
}

function hasNumbers(record: UnknownRecord, keys: string[]): boolean {
  return keys.every((key) => typeof record[key] === "number");
}

export function isMachine(value: unknown): value is Machine {
  if (!isRecord(value)) return false;
  const stringKeys = ["id", "name", "kind", "host", "user", "runtime", "fingerprint", "createdAt"];
  const numberKeys = ["port", "cpus", "memoryMb", "assignedCpus", "assignedMemoryMb"];
  return hasStrings(value, stringKeys) && hasNumbers(value, numberKeys);
}

export function isMachineList(value: unknown): value is Machine[] {
  return Array.isArray(value) && value.every(isMachine);
}

export function isComputer(value: unknown): value is Computer {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["id", "name", "machineId", "status", "createdAt"]) &&
    hasNumbers(value, ["cpus", "memoryMb"]) &&
    hasBooleans(value, ["standalone", "pc", "outdated"]) &&
    isStringList(value.botIds)
  );
}

export function isPCJoin(value: unknown): value is PCJoin {
  return isRecord(value) && isComputer(value.computer) && hasStrings(value, ["joinToken"]);
}

export function isStandaloneJoin(value: unknown): value is StandaloneJoin {
  return (
    isRecord(value) &&
    isComputer(value.computer) &&
    hasStrings(value, ["joinToken", "expiresAt", "docker", "podman", "kubernetes"])
  );
}

function isUpdateStep(value: unknown): boolean {
  return isRecord(value) && hasStrings(value, ["title", "command"]);
}

function isUpdateSteps(value: unknown): boolean {
  return Array.isArray(value) && value.every(isUpdateStep);
}

export function isImageUpdate(value: unknown): value is ImageUpdate {
  return (
    isRecord(value) &&
    typeof value.image === "string" &&
    isUpdateSteps(value.docker) &&
    isUpdateSteps(value.podman) &&
    isUpdateSteps(value.kubernetes)
  );
}

export function isRemovedImages(value: unknown): value is RemovedImages {
  return isRecord(value) && typeof value.removed === "number";
}

export function isAuthStatus(value: unknown): value is AuthStatus {
  return isRecord(value) && hasBooleans(value, ["signedIn", "desktopSetup"]);
}

export function isPushKey(value: unknown): value is PushKey {
  return isRecord(value) && hasStrings(value, ["publicKey"]);
}

export function isPushTestResult(value: unknown): value is PushTestResult {
  return isRecord(value) && typeof value.sent === "number";
}

export function isPushNotice(value: unknown): value is PushNotice {
  return isRecord(value) && hasStrings(value, ["title", "body", "url", "tag"]);
}

export function isScreenTicket(value: unknown): value is ScreenTicket {
  return isRecord(value) && hasStrings(value, ["ticket"]);
}

export function isAppPairing(value: unknown): value is AppPairing {
  return isRecord(value) && hasStrings(value, ["token"]);
}

export function isSharing(value: unknown): value is Sharing {
  return (
    isRecord(value) &&
    hasStrings(value, ["network", "tailscale", "homeAddress", "address", "problem"]) &&
    hasBooleans(value, ["on"])
  );
}

export function isPairingCode(value: unknown): value is PairingCode {
  return isRecord(value) && hasStrings(value, ["code", "expiresAt"]);
}

function isAuthSession(value: unknown): value is AuthSession {
  return (
    isRecord(value) &&
    hasStrings(value, ["id", "name", "createdAt", "lastSeenAt"]) &&
    hasBooleans(value, ["current"])
  );
}

export function isAuthSessionList(value: unknown): value is AuthSession[] {
  return Array.isArray(value) && value.every(isAuthSession);
}

export function isSetup(value: unknown): value is Setup {
  if (!isRecord(value) || typeof value.system !== "string") return false;
  const agent = value.agent;
  const computer = value.computer;
  return (
    isRecord(agent) &&
    hasStrings(agent, ["name", "account", "installCommand", "signInCommand"]) &&
    hasBooleans(agent, ["installed", "signedIn"]) &&
    isRecord(computer) &&
    hasStrings(computer, ["message", "runtime"]) &&
    hasBooleans(computer, ["ready"])
  );
}

function isCLILimit(value: unknown): value is CLILimit {
  return (
    isRecord(value) &&
    hasStrings(value, ["kind", "name", "resetsAt"]) &&
    hasNumbers(value, ["percent"]) &&
    hasBooleans(value, ["reached"])
  );
}

export function isCLIStatus(value: unknown): value is CLIStatus {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["account", "plan", "installCommand", "signInCommand"]) &&
    hasBooleans(value, ["installed", "signedIn"]) &&
    Array.isArray(value.limits) &&
    value.limits.every(isCLILimit)
  );
}

export function isUsage(value: unknown): value is Usage {
  if (!isRecord(value)) return false;
  const stringKeys = ["problem", "agent", "plan", "resetsOn", "checkedAt", "since", "counting"];
  const numbers = [value.used, value.included, value.percent].every(
    (each) => typeof each === "number",
  );
  return (
    hasStrings(value, stringKeys) &&
    hasBooleans(value, ["available"]) &&
    numbers &&
    Array.isArray(value.bots) &&
    Array.isArray(value.people) &&
    isStringList(value.details) &&
    Array.isArray(value.accounts) &&
    value.accounts.every(isAgentAccount)
  );
}

export function isAgentAccount(value: unknown): value is AgentAccount {
  if (!isRecord(value)) return false;
  const stringKeys = [
    "id",
    "label",
    "email",
    "status",
    "plan",
    "resetsOn",
    "outUntil",
    "problem",
    "checkedAt",
  ];
  const numbers = [value.used, value.included, value.percent].every(
    (each) => typeof each === "number",
  );
  return (
    hasStrings(value, stringKeys) &&
    hasBooleans(value, ["reserved"]) &&
    numbers &&
    isStringList(value.bots)
  );
}

export function isComputerList(value: unknown): value is Computer[] {
  return Array.isArray(value) && value.every(isComputer);
}

export function isMachineAccess(value: unknown): value is MachineAccess {
  return isRecord(value) && hasStrings(value, ["publicKey", "command"]);
}

export function isScanMachineResponse(value: unknown): value is ScanMachineResponse {
  return isRecord(value) && hasStrings(value, ["hostKey", "fingerprint"]);
}

export function isMachineCheck(value: unknown): value is MachineCheck {
  return isRecord(value) && hasStrings(value, ["message"]) && hasBooleans(value, ["online"]);
}

export function isConnection(value: unknown): value is Connection {
  if (!isRecord(value)) return false;
  const stringKeys = ["id", "name", "title", "url", "domain", "icon", "status", "authKind"];
  return hasStrings(value, stringKeys) && Array.isArray(value.botIds);
}

export function isConnectionList(value: unknown): value is Connection[] {
  return Array.isArray(value) && value.every(isConnection);
}

export function isConnectionDetails(value: unknown): value is ConnectionDetails {
  return isRecord(value) && isConnection(value.connection) && Array.isArray(value.tools);
}

export function isServerCheck(value: unknown): value is ServerCheck {
  return isRecord(value) && hasStrings(value, ["url", "title", "icon", "domain", "authKind"]);
}

export function isConnectResponse(value: unknown): value is ConnectResponse {
  if (!isRecord(value)) return false;
  return value.connection === undefined || isConnection(value.connection);
}

export function isSignInState(value: unknown): value is SignInState {
  return isRecord(value) && hasStrings(value, ["status"]);
}

export function isAboutResponse(value: unknown): value is AboutResponse {
  return isRecord(value) && hasStrings(value, ["version", "revision", "builtAt"]);
}

function isAmountsByHarness(value: unknown): value is Record<string, number> {
  return isRecord(value) && Object.values(value).every((amount) => typeof amount === "number");
}

function isMemberLimits(value: unknown): value is MemberLimits {
  if (!isRecord(value)) return false;
  return (
    isAmountsByHarness(value.spend) &&
    hasNumbers(value, ["bots", "cpus", "memoryMb", "computers"]) &&
    hasBooleans(value, ["unlimited"]) &&
    hasStrings(value, ["spendResets"])
  );
}

function isMemberUsage(value: unknown): value is MemberUsage {
  return (
    isRecord(value) &&
    isAmountsByHarness(value.spent) &&
    hasNumbers(value, ["bots", "cpus", "memoryMb", "computers"])
  );
}

function isHosting(value: unknown): value is Hosting {
  return (
    isRecord(value) &&
    hasStrings(value, ["mode"]) &&
    hasBooleans(value, [
      "members",
      "devices",
      "standaloneComputers",
      "localMachine",
      "registerPc",
      "phoneSharing",
    ])
  );
}

export function isMe(value: unknown): value is Me {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["id", "name", "role", "workspaceName"]) &&
    isMemberLimits(value.limits) &&
    isMemberUsage(value.usage) &&
    isHosting(value.hosting)
  );
}

function isMember(value: unknown): value is Member {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["id", "name", "role", "createdAt"]) &&
    hasBooleans(value, ["me"]) &&
    (value.limits === undefined || isMemberLimits(value.limits)) &&
    (value.usage === undefined || isMemberUsage(value.usage))
  );
}

export function isMemberList(value: unknown): value is Member[] {
  return Array.isArray(value) && value.every(isMember);
}

function isSecretFieldList(value: unknown): boolean {
  if (!Array.isArray(value)) return false;
  return value.every(
    (field) => isRecord(field) && hasStrings(field, ["name"]) && hasBooleans(field, ["file"]),
  );
}

export function isSecret(value: unknown): value is Secret {
  if (!isRecord(value)) return false;
  const stringKeys = ["id", "name", "site", "lastUsedAt", "lastUsedBy", "createdAt", "updatedAt"];
  return hasStrings(value, stringKeys) && isSecretFieldList(value.fields);
}

function isBotSecretAccess(value: unknown): value is BotSecretAccess {
  return isRecord(value) && hasStrings(value, ["botId"]) && hasBooleans(value, ["alwaysAllow"]);
}

function isSecretUse(value: unknown): value is SecretUse {
  if (!isRecord(value)) return false;
  return hasStrings(value, ["id", "secretName", "botId", "kind", "approval", "createdAt"]);
}

export function isSecretUsePage(value: unknown): value is SecretUsePage {
  return (
    isRecord(value) &&
    Array.isArray(value.activity) &&
    value.activity.every(isSecretUse) &&
    hasBooleans(value, ["hasOlderActivity"])
  );
}

export function isVault(value: unknown): value is Vault {
  if (!isRecord(value)) return false;
  return (
    Array.isArray(value.secrets) &&
    value.secrets.every(isSecret) &&
    Array.isArray(value.bots) &&
    value.bots.every(isBotSecretAccess) &&
    Array.isArray(value.activity) &&
    value.activity.every(isSecretUse) &&
    (value.hasOlderActivity === undefined || typeof value.hasOlderActivity === "boolean")
  );
}

export function isModelEndpoint(value: unknown): value is ModelEndpoint {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["id", "name", "baseUrl", "provider", "logo", "checkedAt", "problem"]) &&
    hasNumbers(value, ["modelCount", "pinnedCount"]) &&
    hasBooleans(value, ["hasKey"])
  );
}

export function isModelEndpointList(value: unknown): value is ModelEndpoint[] {
  return Array.isArray(value) && value.every(isModelEndpoint);
}

function isEndpointModel(value: unknown): value is EndpointModel {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, [
      "endpointId",
      "endpointName",
      "modelId",
      "selectionId",
      "name",
      "vendor",
      "logo",
    ]) &&
    hasNumbers(value, ["contextLength", "inputPerMillion", "outputPerMillion"]) &&
    hasBooleans(value, ["tools", "images", "pinned"])
  );
}

export function isEndpointModelList(value: unknown): value is EndpointModel[] {
  return Array.isArray(value) && value.every(isEndpointModel);
}

export function isDollarSpending(value: unknown): value is DollarSpending {
  if (!isRecord(value)) return false;
  return (
    hasStrings(value, ["since"]) &&
    hasNumbers(value, ["total"]) &&
    Array.isArray(value.bots) &&
    Array.isArray(value.people)
  );
}

function isModelProvider(value: unknown): value is ModelProvider {
  return isRecord(value) && hasStrings(value, ["id", "name", "baseUrl", "logo"]);
}

export function isModelProviderList(value: unknown): value is ModelProvider[] {
  return Array.isArray(value) && value.every(isModelProvider);
}

export function isBotPageList(value: unknown): value is BotPage[] {
  return (
    Array.isArray(value) &&
    value.every(
      (page) =>
        isRecord(page) &&
        hasStrings(page, ["file", "title", "sessionId", "taskId", "taskTitle", "shownAt"]),
    )
  );
}

function isBrowserTab(value: unknown): value is BrowserTab {
  if (!isRecord(value)) return false;
  return hasStrings(value, ["id", "title", "url"]) && hasBooleans(value, ["active"]);
}

function hasOptionalTabs(record: UnknownRecord): boolean {
  const tabs = record.tabs;
  return tabs === undefined || tabs === null || (Array.isArray(tabs) && tabs.every(isBrowserTab));
}

export function isBrowserView(value: unknown): value is BrowserView {
  if (!isRecord(value) || typeof value.type !== "string") return false;
  const visibleIsValid = value.visible === undefined || typeof value.visible === "boolean";
  return visibleIsValid && hasOptionalTabs(value);
}
