import { describe, expect, it } from "vite-plus/test";

import {
  addressToUrl,
  applyBrowserView,
  browserStatusLabel,
  emptyBrowserState,
  parseBrowserView,
} from "~/features/computer/browser-state";

const tab = { id: "1", title: "Example", url: "https://example.com", active: true };

describe("browser state", () => {
  it("reads a frame message", () => {
    const view = parseBrowserView(
      JSON.stringify({ type: "frame", frame: "abc", width: 1280, height: 800, visible: true }),
    );
    expect(view).not.toBeNull();
    const state = applyBrowserView(emptyBrowserState, view ?? { type: "", visible: false });
    expect(state.frame).toEqual({ source: "data:image/jpeg;base64,abc", width: 1280, height: 800 });
    expect(state.visible).toBe(true);
  });

  it("rejects text that is not a browser view", () => {
    expect(parseBrowserView("not json")).toBeNull();
    expect(parseBrowserView(JSON.stringify({ frame: "abc" }))).toBeNull();
    expect(parseBrowserView(JSON.stringify({ type: "tabs", tabs: [{ id: 1 }] }))).toBeNull();
  });

  it("accepts tabs sent as null", () => {
    const view = parseBrowserView(JSON.stringify({ type: "tabs", tabs: null, visible: false }));
    expect(view).not.toBeNull();
    const withTabs = { ...emptyBrowserState, tabs: [tab] };
    expect(applyBrowserView(withTabs, view ?? { type: "", visible: false }).tabs).toEqual([]);
  });

  it("keeps the tabs when a frame arrives", () => {
    const withTabs = applyBrowserView(emptyBrowserState, {
      type: "tabs",
      tabs: [tab],
      visible: false,
    });
    const next = applyBrowserView(withTabs, {
      type: "frame",
      frame: "x",
      width: 1,
      height: 1,
      visible: false,
    });
    expect(next.tabs).toEqual([tab]);
  });

  it("forgets the picture and tabs when the browser closes", () => {
    const open = applyBrowserView(emptyBrowserState, {
      type: "tabs",
      tabs: [tab],
      visible: true,
    });
    expect(applyBrowserView(open, { type: "closed", visible: false })).toEqual({
      ...emptyBrowserState,
      closed: true,
    });
  });

  it("reopens when tabs arrive after closing", () => {
    const closed = applyBrowserView(emptyBrowserState, { type: "closed", visible: false });
    expect(applyBrowserView(closed, { type: "tabs", tabs: [tab], visible: false }).closed).toBe(
      false,
    );
  });

  it("keeps an error until the browser shows again", () => {
    const failed = applyBrowserView(emptyBrowserState, {
      type: "error",
      error: "boom",
      visible: false,
    });
    expect(failed.error).toBe("boom");
    expect(applyBrowserView(failed, { type: "tabs", tabs: [], visible: false }).error).toBeNull();
  });

  it("turns what the user typed into an address", () => {
    expect(addressToUrl("https://example.com/a")).toBe("https://example.com/a");
    expect(addressToUrl("example.com")).toBe("https://example.com");
    expect(addressToUrl("localhost:3000/app")).toBe("http://localhost:3000/app");
    expect(addressToUrl("about:blank")).toBe("about:blank");
    expect(addressToUrl("  ")).toBeNull();
    expect(addressToUrl("cat pictures")).toBe("https://duckduckgo.com/?q=cat%20pictures");
  });

  it("says what the browser is waiting for", () => {
    expect(browserStatusLabel("connecting", emptyBrowserState)).toBe("Connecting to the browser…");
    expect(browserStatusLabel("connected", emptyBrowserState)).toBe("Loading the page…");
    const closed = { ...emptyBrowserState, closed: true };
    expect(browserStatusLabel("disconnected", closed)).toBe("");
  });
});
