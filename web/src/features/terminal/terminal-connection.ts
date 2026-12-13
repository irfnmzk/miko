import { terminalStreamUrl } from "~/api/client";
import { isTerminalControl } from "~/api/guards";
import type { TerminalControl } from "~/api/types";

const initialRetryDelayMs = 500;
const maximumRetryDelayMs = 10_000;
const textEncoder = new TextEncoder();

export interface TerminalConnectionHandlers {
  readonly onOpen: () => void;
  readonly onOutput: (text: string, replacesScreen: boolean) => void;
  readonly onExit: (exitCode: number) => void;
}

export interface TerminalConnection {
  readonly isOpen: () => boolean;
  readonly sendText: (text: string) => void;
  readonly sendBytes: (bytes: Uint8Array<ArrayBuffer>) => void;
  readonly resize: (columns: number, rows: number) => void;
  readonly close: () => void;
}

function parseControl(data: string): TerminalControl | null {
  try {
    const parsed: unknown = JSON.parse(data);
    return isTerminalControl(parsed) ? parsed : null;
  } catch {
    return null;
  }
}

function exitCodeOf(control: TerminalControl): number {
  return control.exitCode ?? 0;
}

export function connectTerminal(
  terminalId: string,
  handlers: TerminalConnectionHandlers,
): TerminalConnection {
  let socket: WebSocket | null = null;
  let retryDelayMs = initialRetryDelayMs;
  let retryTimer: ReturnType<typeof setTimeout> | undefined;
  let stopped = false;
  let exited = false;
  let size: { columns: number; rows: number } | null = null;

  const isOpen = () => socket?.readyState === WebSocket.OPEN;

  const sendResize = () => {
    if (!size || !isOpen()) return;
    socket?.send(JSON.stringify({ type: "resize", columns: size.columns, rows: size.rows }));
  };

  function scheduleReconnect() {
    if (stopped || exited) return;
    retryTimer = setTimeout(open, retryDelayMs);
    retryDelayMs = Math.min(retryDelayMs * 2, maximumRetryDelayMs);
  }

  function open() {
    const current = new WebSocket(terminalStreamUrl(terminalId));
    const decoder = new TextDecoder();
    let replacesScreen = true;
    current.binaryType = "arraybuffer";
    socket = current;
    current.addEventListener("open", () => {
      retryDelayMs = initialRetryDelayMs;
      sendResize();
      handlers.onOpen();
    });
    current.addEventListener("message", (message: MessageEvent<unknown>) => {
      if (message.data instanceof ArrayBuffer) {
        const text = decoder.decode(new Uint8Array(message.data), { stream: true });
        handlers.onOutput(text, replacesScreen);
        replacesScreen = false;
        return;
      }
      if (typeof message.data !== "string") return;
      const control = parseControl(message.data);
      if (control?.type !== "exit") return;
      exited = true;
      handlers.onExit(exitCodeOf(control));
    });
    current.addEventListener("close", () => {
      if (socket === current) scheduleReconnect();
    });
  }

  open();

  return {
    isOpen,
    sendText: (text) => {
      if (isOpen() && text.length > 0) socket?.send(textEncoder.encode(text));
    },
    sendBytes: (bytes) => {
      if (isOpen() && bytes.length > 0) socket?.send(bytes);
    },
    resize: (columns, rows) => {
      size = { columns, rows };
      sendResize();
    },
    close: () => {
      stopped = true;
      clearTimeout(retryTimer);
      socket?.close();
    },
  };
}
