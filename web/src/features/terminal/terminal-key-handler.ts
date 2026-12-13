import {
  type ShortcutEvent,
  isTerminalToggleShortcut,
  terminalClearShortcutData,
  terminalDeleteShortcutData,
  terminalNavigationShortcutData,
} from "~/features/terminal/terminal-shortcuts";
import { platformIsMac } from "~/lib/mod-shortcut";
import type { GhosttyTerminalSurface } from "~/terminal/ghostty/surface";

export function terminalPromptNavigationData(
  terminal: Pick<GhosttyTerminalSurface, "isAlternateScreen">,
  event: ShortcutEvent,
  platform?: string,
): string | null {
  return terminal.isAlternateScreen() ? null : terminalNavigationShortcutData(event, platform);
}

function shellShortcutData(
  terminal: GhosttyTerminalSurface | null,
  event: KeyboardEvent,
): string | null {
  const navigation = terminal ? terminalPromptNavigationData(terminal, event) : null;
  return navigation ?? terminalDeleteShortcutData(event) ?? terminalClearShortcutData(event);
}

export function createTerminalKeyHandler(
  readTerminal: () => GhosttyTerminalSurface | null,
  sendInput: (data: string) => void,
): (event: KeyboardEvent) => boolean {
  return (event) => {
    if (isTerminalToggleShortcut(event, platformIsMac(navigator.platform))) return false;
    const data = shellShortcutData(readTerminal(), event);
    if (data === null) return true;
    event.preventDefault();
    event.stopPropagation();
    sendInput(data);
    return false;
  };
}
