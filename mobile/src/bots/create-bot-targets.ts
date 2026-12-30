import type { SelectionRequest } from "~/api/types";
import { defaultSelection } from "~/features/composer/harness-selection";

import type { Connection } from "@/api/connection";
import type { LiveWorkspace } from "@/live/live-store";
import type { Workspace } from "@/workspaces/workspaces-store";

export type CreateBotAvailability =
  | "ready"
  | "unpaired"
  | "reconnecting"
  | "loading-access"
  | "loading-catalog"
  | "catalog-error"
  | "bot-limit"
  | "no-models";

export interface CreateBotTarget {
  server: string;
  name: string;
  disambiguator: string;
  availability: CreateBotAvailability;
  detail: string;
  selection: SelectionRequest | null;
}

function makeTarget(
  workspace: Workspace,
  name: string,
  availability: CreateBotAvailability,
  detail: string,
  selection: SelectionRequest | null = null,
): CreateBotTarget {
  return {
    server: workspace.server,
    name,
    disambiguator: "",
    availability,
    detail,
    selection,
  };
}

function workspaceName(workspace: Workspace, live: LiveWorkspace | undefined): string {
  return live?.workspaceName || workspace.name;
}

function ownBotCount(live: LiveWorkspace): number {
  return live.bots.filter((bot) => bot.ownerId === live.me?.id).length;
}

function canCreateBot(live: LiveWorkspace): boolean {
  if (live.me === undefined) return false;
  return live.me.limits.unlimited || ownBotCount(live) < live.me.limits.bots;
}

function availableSelection(live: LiveWorkspace): SelectionRequest | null {
  return defaultSelection(live.harnesses.filter((catalog) => catalog.available));
}

function createBotTarget(
  workspace: Workspace,
  connections: Readonly<Record<string, Connection>>,
  byServer: Readonly<Record<string, LiveWorkspace>>,
): CreateBotTarget {
  const live = byServer[workspace.server];
  const name = workspaceName(workspace, live);
  if (connections[workspace.server] === undefined) {
    return makeTarget(
      workspace,
      name,
      "unpaired",
      "This workspace is no longer paired on this phone.",
    );
  }
  if (live === undefined) {
    return makeTarget(workspace, name, "reconnecting", "Connecting to this workspace.");
  }
  if (live.error) return makeTarget(workspace, name, "reconnecting", live.error);
  if (!live.connected) {
    return makeTarget(workspace, name, "reconnecting", "Reconnecting to this workspace.");
  }
  if (live.me === undefined) {
    return makeTarget(workspace, name, "loading-access", "Checking whether you can create bots.");
  }
  if (!canCreateBot(live)) {
    return makeTarget(
      workspace,
      name,
      "bot-limit",
      "You've reached your bot limit. Ask the workspace owner for more.",
    );
  }
  if (!live.harnessesLoaded) {
    if (live.harnessesError) {
      return makeTarget(
        workspace,
        name,
        "catalog-error",
        "Couldn't load coding agents. Reconnect to try again.",
      );
    }
    return makeTarget(workspace, name, "loading-catalog", "Checking available coding agents.");
  }
  const selection = availableSelection(live);
  if (selection === null) {
    return makeTarget(
      workspace,
      name,
      "no-models",
      "On desktop, open Settings > Harnesses to set up a coding agent.",
    );
  }
  return makeTarget(workspace, name, "ready", "Ready to create a bot.", selection);
}

export function createBotTargets(
  workspaces: readonly Workspace[],
  connections: Readonly<Record<string, Connection>>,
  byServer: Readonly<Record<string, LiveWorkspace>>,
): CreateBotTarget[] {
  const targets = workspaces.map((workspace) => createBotTarget(workspace, connections, byServer));
  const names = new Map<string, number>();
  for (const target of targets) names.set(target.name, (names.get(target.name) ?? 0) + 1);
  for (const target of targets) {
    if ((names.get(target.name) ?? 0) > 1) target.disambiguator = target.server;
  }
  return targets;
}

export interface CreateBotAction {
  enabled: boolean;
  message: string;
}

export function createBotAction(targets: readonly CreateBotTarget[]): CreateBotAction {
  if (targets.some((target) => target.availability === "ready")) {
    return { enabled: true, message: "" };
  }
  if (targets.length === 0) {
    return { enabled: false, message: "Add a workspace before creating a bot." };
  }
  const availability = new Set(targets.map((target) => target.availability));
  if (availability.size !== 1) {
    return { enabled: false, message: "No workspace is ready to create a bot." };
  }
  switch (targets[0]?.availability) {
    case "unpaired":
      return { enabled: false, message: "Pair a workspace again before creating a bot." };
    case "reconnecting":
      return {
        enabled: false,
        message: "Wait for a workspace to reconnect before creating a bot.",
      };
    case "loading-access":
      return { enabled: false, message: "Checking whether you can create a bot." };
    case "loading-catalog":
      return { enabled: false, message: "Checking available coding agents." };
    case "catalog-error":
      return { enabled: false, message: "Couldn't load coding agents. Reconnect to try again." };
    case "bot-limit":
      return {
        enabled: false,
        message:
          "You've reached your bot limit in every connected workspace. Ask the workspace owner for more.",
      };
    case "no-models":
      return {
        enabled: false,
        message:
          "No connected workspace has an available model. On desktop, open Settings > Harnesses to set up a coding agent.",
      };
    case "ready":
      return { enabled: true, message: "" };
  }
  return { enabled: false, message: "No workspace is ready to create a bot." };
}
