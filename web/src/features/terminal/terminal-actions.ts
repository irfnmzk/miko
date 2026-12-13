import { closeTerminal, openTerminal } from "~/api/client";
import type { Terminal } from "~/api/types";
import { refreshTerminals } from "~/state/sync";
import {
  activeTerminalId,
  queueTerminalInput,
  removeTerminal,
  requestTerminalFocus,
  sessionTerminals,
  setActiveTerminal,
  setTerminalDrawerOpen,
  terminalsLoaded,
  upsertTerminal,
  useTerminalStore,
} from "~/state/terminal-store";

const initialGrid = { columns: 80, rows: 24 };
const launchesInFlight = new Map<string, Promise<Terminal>>();

async function ensureTerminalsLoaded(sessionId: string): Promise<void> {
  if (terminalsLoaded(useTerminalStore.getState(), sessionId)) return;
  await refreshTerminals(sessionId);
}

export function activateTerminal(sessionId: string, terminalId: string) {
  setActiveTerminal(sessionId, terminalId);
  requestTerminalFocus(sessionId, terminalId);
}

async function launchTerminalOnce(sessionId: string): Promise<Terminal> {
  const terminal = await openTerminal(sessionId, initialGrid);
  upsertTerminal(terminal);
  activateTerminal(sessionId, terminal.id);
  return terminal;
}

export function launchTerminal(sessionId: string): Promise<Terminal> {
  const inFlight = launchesInFlight.get(sessionId);
  if (inFlight) return inFlight;
  const launch = launchTerminalOnce(sessionId).finally(() => launchesInFlight.delete(sessionId));
  launchesInFlight.set(sessionId, launch);
  return launch;
}

function reusableTerminal(sessionId: string): Terminal | undefined {
  const state = useTerminalStore.getState();
  const terminals = sessionTerminals(state, sessionId);
  const active = terminals.find((terminal) => terminal.id === activeTerminalId(state, sessionId));
  if (active?.running) return active;
  return terminals.find((terminal) => terminal.running);
}

export async function openTerminalDrawer(sessionId: string): Promise<void> {
  setTerminalDrawerOpen(sessionId, true);
  await ensureTerminalsLoaded(sessionId);
  if (sessionTerminals(useTerminalStore.getState(), sessionId).length === 0) {
    await launchTerminal(sessionId);
    return;
  }
  requestTerminalFocus(sessionId, activeTerminalId(useTerminalStore.getState(), sessionId));
}

export function toggleTerminalDrawer(sessionId: string): Promise<void> {
  if (useTerminalStore.getState().openBySession[sessionId] === true) {
    setTerminalDrawerOpen(sessionId, false);
    return Promise.resolve();
  }
  return openTerminalDrawer(sessionId);
}

function neighborAfterClosing(terminal: Terminal): Terminal | undefined {
  const terminals = sessionTerminals(useTerminalStore.getState(), terminal.sessionId);
  const index = terminals.findIndex((existing) => existing.id === terminal.id);
  const remaining = terminals.filter((existing) => existing.id !== terminal.id);
  return remaining[Math.min(index, remaining.length - 1)];
}

export async function closeTerminalTab(terminal: Terminal): Promise<void> {
  const state = useTerminalStore.getState();
  const wasActive = activeTerminalId(state, terminal.sessionId) === terminal.id;
  const neighbor = neighborAfterClosing(terminal);
  await closeTerminal(terminal.id);
  removeTerminal(terminal);
  if (!neighbor) {
    setTerminalDrawerOpen(terminal.sessionId, false);
    return;
  }
  if (wasActive) activateTerminal(terminal.sessionId, neighbor.id);
}

export async function runInTerminal(sessionId: string, command: string): Promise<void> {
  setTerminalDrawerOpen(sessionId, true);
  await ensureTerminalsLoaded(sessionId);
  const target = reusableTerminal(sessionId) ?? (await launchTerminal(sessionId));
  activateTerminal(sessionId, target.id);
  queueTerminalInput(target.id, `${command}\r`);
}

export function reportTerminalFailure(action: Promise<unknown>) {
  action.catch((error: unknown) => console.error("Terminal action failed.", error));
}
