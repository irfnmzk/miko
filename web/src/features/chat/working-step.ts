import type { Item } from "~/api/types";
import { ItemThought, ItemToolCall } from "~/api/types";

const botToolSteps: Record<string, string> = {
  send_to_chat: "Posting in the group",
  read_chat: "Reading the group",
  message_bot: "Messaging a teammate",
  memory: "Saving to memory",
  find_tools: "Looking for the right app",
  use_tool: "Using a connected app",
  propose_connection: "Asking to connect an app",
  request_sign_in: "Asking you to sign in",
  add_task: "Updating its tasks",
  update_task: "Updating its tasks",
  list_tasks: "Checking its tasks",
  ask_user: "Asking you",
  request_approval: "Asking you",
  start_thread: "Starting a thread",
  message_thread: "Messaging a thread",
  stop_thread: "Stopping a thread",
  clean_up_thread: "Cleaning up a thread",
  read_thread: "Reading a thread",
  message_main_chat: "Writing to the main chat",
  read_miko_skill: "Reading a skill",
  computer_observe: "Looking at the screen",
  computer_act: "Using the screen",
  request_takeover: "Asking you to take over",
  cancel_takeover: "Taking back the screen",
  request_computer: "Getting a computer",
  list_computers: "Checking computers",
  search_history: "Checking past chats",
  read_history: "Checking past chats",
  create_routine: "Setting up a routine",
  update_routine: "Changing a routine",
  delete_routine: "Removing a routine",
  list_routines: "Checking its routines",
  create_watcher: "Setting up a watcher",
  update_watcher: "Changing a watcher",
  delete_watcher: "Removing a watcher",
  list_watchers: "Checking its watchers",
  set_job: "Updating its job",
  set_name: "Changing its name",
  list_secrets: "Checking its vault",
  use_secret: "Unlocking a key",
  request_secret: "Asking you for a key",
  request_login: "Asking you for a login",
  sign_in: "Signing in",
};

function fileName(text: string): string {
  const path = /(?:~|\.{0,2})?\/?[\w.-]+(?:\/[\w.-]+)*\.\w{1,8}/.exec(text)?.[0] ?? "";
  return path.split("/").pop() ?? "";
}

function hostOf(text: string): string {
  const url = /https?:\/\/([^/\s"']+)/.exec(text)?.[1] ?? "";
  return url.replace(/^www\./, "");
}

function commandStep(command: string): string {
  const trimmed = command.trim();
  if (trimmed.startsWith("browser open")) {
    const host = hostOf(trimmed);
    return host === "" ? "Opening a page in the browser" : `Opening ${host}`;
  }
  if (trimmed.startsWith("browser")) return "Using the browser";
  if (/^git\b/.test(trimmed)) return "Working with git";
  if (/^(curl|wget)\b/.test(trimmed)) return "Downloading";
  return "Running a command";
}

function withName(action: string, name: string, fallback: string): string {
  return name === "" ? fallback : `${action} ${name}`;
}

function botToolName(title: string): string | null {
  return /^@miko\/(\w+)/.exec(title)?.[1] ?? null;
}

export function toolCallStep(kind: string, title: string, input: string): string {
  const botTool = botToolName(title);
  if (botTool !== null) return botToolSteps[botTool] ?? "Working";
  if (kind === "search" || title === "web_search") return "Searching the web";
  if (kind === "fetch") return withName("Reading", hostOf(input), "Reading a web page");
  if (kind === "read") return withName("Reading", fileName(`${title} ${input}`), "Reading a file");
  if (kind === "edit" || kind === "delete" || kind === "move") {
    return withName("Writing", fileName(`${title} ${input}`), "Writing a file");
  }
  if (kind === "execute") return commandStep(input === "" ? title : input);
  if (kind === "think") return "Thinking";
  return "Working";
}

export function workingStep(items: readonly Item[]): string {
  const last = items.findLast((item) => item.kind === ItemToolCall || item.kind === ItemThought);
  if (last === undefined) return "Working";
  if (last.kind === ItemThought) return "Thinking";
  const call = last.toolCall;
  return call === undefined ? "Working" : toolCallStep(call.kind, call.title, call.input);
}
