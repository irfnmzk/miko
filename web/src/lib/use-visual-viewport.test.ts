import { describe, expect, it, vi } from "vite-plus/test";

import { followVisualViewport } from "~/lib/use-visual-viewport";

class ListenerTarget {
  private listeners = new Map<string, Set<EventListener>>();

  addEventListener(type: string, listener: EventListener) {
    const listeners = this.listeners.get(type) ?? new Set<EventListener>();
    listeners.add(listener);
    this.listeners.set(type, listeners);
  }

  removeEventListener(type: string, listener: EventListener) {
    this.listeners.get(type)?.delete(listener);
  }

  dispatch(type: string) {
    for (const listener of this.listeners.get(type) ?? []) listener(new Event(type));
  }
}

describe("visual viewport", () => {
  it("follows viewport changes and removes listeners on cleanup", () => {
    const viewport = Object.assign(new ListenerTarget(), { height: 640 });
    const page = Object.assign(new ListenerTarget(), { scrollY: 12, scrollTo: vi.fn() });
    const root = { style: { setProperty: vi.fn(), removeProperty: vi.fn() } };

    const cleanup = followVisualViewport(viewport, root, page);

    expect(root.style.setProperty).toHaveBeenLastCalledWith("--visual-viewport-height", "640px");
    expect(page.scrollTo).toHaveBeenCalledWith(0, 0);

    viewport.height = 384;
    viewport.dispatch("resize");
    expect(root.style.setProperty).toHaveBeenLastCalledWith("--visual-viewport-height", "384px");

    cleanup();
    viewport.height = 240;
    viewport.dispatch("scroll");
    page.dispatch("scroll");

    expect(root.style.setProperty).toHaveBeenCalledTimes(2);
    expect(root.style.removeProperty).toHaveBeenCalledWith("--visual-viewport-height");
  });
});
