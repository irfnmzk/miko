import { useRef, useState } from "react";
import type WebView from "react-native-webview";
import type { WebViewMessageEvent } from "react-native-webview";

import { describeError } from "@/api/connection";
import { holdScreen, newScreenTicket, wakeComputer } from "@/api/endpoints";
import { useConnection } from "@/workspaces/server-context";

type ScreenState = "loading" | "connecting" | "connected" | "disconnected";

function readState(data: string): string {
  try {
    const message: unknown = JSON.parse(data);
    if (typeof message !== "object" || message === null || !("state" in message)) return "";
    return typeof message.state === "string" ? message.state : "";
  } catch {
    return "";
  }
}

export function useBotScreen(botId: string) {
  const connection = useConnection();
  const webView = useRef<WebView<object>>(null);
  const [state, setState] = useState<ScreenState>("loading");
  const [control, setControl] = useState(false);
  const [typing, setTyping] = useState(false);
  const [error, setError] = useState("");

  async function connect(): Promise<void> {
    setState("connecting");
    setError("");
    try {
      await wakeComputer(connection, botId).catch(() => undefined);
      const ticket = await newScreenTicket(connection, botId);
      webView.current?.postMessage(JSON.stringify({ botId, ticket, control }));
    } catch (failure) {
      setState("disconnected");
      setError(describeError(failure, "Couldn't open the screen."));
    }
  }

  function handleMessage(event: WebViewMessageEvent): void {
    const next = readState(event.nativeEvent.data);
    if (next === "ready") void connect();
    if (next === "connected") setState("connected");
    if (next === "disconnected") setState("disconnected");
  }

  function toggleKeyboard(): void {
    const next = !typing;
    setTyping(next);
    if (next) webView.current?.requestFocus();
    webView.current?.postMessage(JSON.stringify({ keyboard: next }));
  }

  async function toggleControl(): Promise<void> {
    const next = !control;
    setControl(next);
    if (!next) setTyping(false);
    webView.current?.postMessage(JSON.stringify({ control: next }));
    await holdScreen(connection, botId, next).catch(() => undefined);
  }

  return {
    webView,
    url: `${connection.server}/screen.html`,
    state,
    control,
    typing,
    error,
    toggleKeyboard,
    reconnect: () => void connect(),
    toggleControl: () => void toggleControl(),
    release: () => void holdScreen(connection, botId, false).catch(() => undefined),
    handleMessage,
  };
}
