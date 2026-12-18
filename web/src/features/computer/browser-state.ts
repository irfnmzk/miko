import type { BrowserTab, BrowserView } from "~/api/types";
import {
  BrowserViewClosed,
  BrowserViewError,
  BrowserViewFrame,
  BrowserViewTabs,
} from "~/api/types";
import { isBrowserView } from "~/api/guards";
import type { ScreenStatus } from "~/features/computer/screen-status";

export interface BrowserFrame {
  source: string;
  width: number;
  height: number;
}

export interface BrowserState {
  frame: BrowserFrame | null;
  tabs: BrowserTab[];
  visible: boolean;
  closed: boolean;
  error: string | null;
}

export const emptyBrowserState: BrowserState = {
  frame: null,
  tabs: [],
  visible: false,
  closed: false,
  error: null,
};

export function parseBrowserView(text: string): BrowserView | null {
  try {
    const value: unknown = JSON.parse(text);
    return isBrowserView(value) ? value : null;
  } catch {
    return null;
  }
}

function frameOf(view: BrowserView, previous: BrowserFrame | null): BrowserFrame | null {
  if (!view.frame) return previous;
  return {
    source: `data:image/jpeg;base64,${view.frame}`,
    width: view.width ?? previous?.width ?? 0,
    height: view.height ?? previous?.height ?? 0,
  };
}

export function applyBrowserView(state: BrowserState, view: BrowserView): BrowserState {
  const visible = view.visible;
  switch (view.type) {
    case BrowserViewFrame:
      return { ...state, frame: frameOf(view, state.frame), visible, closed: false, error: null };
    case BrowserViewTabs:
      return { ...state, tabs: view.tabs ?? [], visible, closed: false, error: null };
    case BrowserViewClosed:
      return { ...emptyBrowserState, closed: true };
    case BrowserViewError:
      return { ...state, error: view.error || "The browser hit an error." };
    default:
      return state;
  }
}

export function activeTab(tabs: BrowserTab[]): BrowserTab | null {
  return tabs.find((tab) => tab.active) ?? null;
}

export function isBrowserShowing(view: BrowserView): boolean {
  return view.type === BrowserViewFrame || view.type === BrowserViewTabs;
}

const schemePattern = /^[a-z][a-z0-9+.-]*:/i;
const localPattern = /^(localhost|127\.0\.0\.1|\[::1\])(:\d+)?(\/|$)/i;

export function addressToUrl(address: string): string | null {
  const trimmed = address.trim();
  if (trimmed === "") return null;
  if (localPattern.test(trimmed)) return `http://${trimmed}`;
  if (schemePattern.test(trimmed) && !/\s/.test(trimmed)) return trimmed;
  if (!/\s/.test(trimmed) && trimmed.includes(".")) return `https://${trimmed}`;
  return `https://duckduckgo.com/?q=${encodeURIComponent(trimmed)}`;
}

export function browserStatusLabel(status: ScreenStatus, state: BrowserState): string {
  if (state.closed) return "";
  if (status === "connecting") return "Connecting to the browser…";
  if (status === "disconnected") return "Browser disconnected. Reconnecting…";
  return state.frame === null ? "Loading the page…" : "";
}
