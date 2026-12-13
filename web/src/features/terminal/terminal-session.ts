import { describeError } from "~/api/client";
import { connectTerminal } from "~/features/terminal/terminal-connection";
import { binaryInputBytes } from "~/features/terminal/terminal-input-bytes";
import { createTerminalKeyHandler } from "~/features/terminal/terminal-key-handler";
import { writeTerminalOutput } from "~/features/terminal/terminal-output";
import { writeSystemMessage } from "~/features/terminal/terminal-system-message";
import { terminalThemeFromApp } from "~/features/terminal/terminal-theme";
import { subscribeAppearance } from "~/lib/use-appearance";
import { takeQueuedTerminalInput, useTerminalStore } from "~/state/terminal-store";
import { GhosttyTerminalSurface } from "~/terminal/ghostty/surface";
import { isTerminalUrl } from "~/terminal/terminal-links";

const initialFitDelayMs = 30;

export interface TerminalSessionController {
  readonly setVisible: (visible: boolean) => void;
  readonly focus: () => void;
  readonly dispose: () => void;
}

function openTerminalLink(text: string) {
  if (isTerminalUrl(text)) window.open(text, "_blank", "noopener,noreferrer");
}

function fitKeepingBottom(surface: GhosttyTerminalSurface) {
  const wasAtBottom = surface.isAtBottom();
  surface.fit();
  if (wasAtBottom) surface.scrollToBottom();
}

function showExited(terminal: GhosttyTerminalSurface) {
  terminal.input.readOnly = true;
  writeSystemMessage(terminal, "Process exited");
}

export function startTerminalSession(
  mount: HTMLElement,
  terminalId: string,
  initiallyVisible: boolean,
): TerminalSessionController {
  let surface: GhosttyTerminalSurface | null = null;
  let visible = initiallyVisible;
  let disposed = false;
  let exited = false;
  let focusWhenReady = false;
  let outputBeforeSurface = "";
  let fitTimer: ReturnType<typeof setTimeout> | undefined;

  const connection = connectTerminal(terminalId, {
    onOpen: () => flushQueuedInput(),
    onOutput: (text, replacesScreen) => {
      if (!surface) {
        outputBeforeSurface = replacesScreen ? text : outputBeforeSurface + text;
        return;
      }
      writeTerminalOutput(surface, text, replacesScreen);
    },
    onExit: () => {
      exited = true;
      if (surface) showExited(surface);
    },
  });

  function flushQueuedInput() {
    if (!connection.isOpen()) return;
    connection.sendText(takeQueuedTerminalInput(terminalId));
  }

  const stopWatchingQueue = useTerminalStore.subscribe((state) => {
    if (state.queuedInputByTerminal[terminalId]) flushQueuedInput();
  });

  const stopWatchingAppearance = subscribeAppearance(() =>
    surface?.setTheme(terminalThemeFromApp(mount)),
  );

  const adoptSurface = (created: GhosttyTerminalSurface) => {
    surface = created;
    created.setVisible(visible);
    created.setTheme(terminalThemeFromApp(mount));
    created.input.readOnly = exited;
    if (outputBeforeSurface.length > 0) created.write(outputBeforeSurface);
    outputBeforeSurface = "";
    if (exited) showExited(created);
    fitTimer = setTimeout(() => fitKeepingBottom(created), initialFitDelayMs);
    if (focusWhenReady) created.focus();
  };

  GhosttyTerminalSurface.create(mount, {
    theme: terminalThemeFromApp(mount),
    get visible() {
      return visible;
    },
    onData: (data) => connection.sendText(data),
    onBinary: (data) => connection.sendBytes(binaryInputBytes(data)),
    onReply: (data) => connection.sendText(data),
    onResize: (columns, rows) => connection.resize(columns, rows),
    onSelectionChange: () => undefined,
    beforeKey: createTerminalKeyHandler(
      () => surface,
      (data) => connection.sendText(data),
    ),
    onLinkActivate: openTerminalLink,
    canActivateLink: isTerminalUrl,
  })
    .then((created) => {
      if (disposed) created.dispose();
      else adoptSurface(created);
    })
    .catch((error: unknown) => {
      if (disposed) return;
      const message = describeError(error, "Unable to initialize libghostty-vt");
      mount.textContent = `${message}. Close and reopen the terminal to retry.`;
    });

  return {
    setVisible: (nextVisible) => {
      visible = nextVisible;
      surface?.setVisible(nextVisible);
    },
    focus: () => {
      focusWhenReady = surface === null;
      surface?.focus();
    },
    dispose: () => {
      disposed = true;
      clearTimeout(fitTimer);
      stopWatchingQueue();
      stopWatchingAppearance();
      connection.close();
      surface?.dispose();
      surface = null;
    },
  };
}
