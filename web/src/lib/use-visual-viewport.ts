import { useEffect } from "react";

const heightVariable = "--visual-viewport-height";

type ListenerTarget = {
  addEventListener: (type: string, listener: EventListener) => void;
  removeEventListener: (type: string, listener: EventListener) => void;
};

type Viewport = ListenerTarget & { height: number };

type Page = ListenerTarget & {
  scrollY: number;
  scrollTo: (x: number, y: number) => void;
};

type Root = {
  style: Pick<CSSStyleDeclaration, "setProperty" | "removeProperty">;
};

export function followVisualViewport(viewport: Viewport, root: Root, page: Page) {
  const follow: EventListener = () => {
    root.style.setProperty(heightVariable, `${viewport.height}px`);
    if (page.scrollY !== 0) page.scrollTo(0, 0);
  };

  follow(new Event("resize"));
  viewport.addEventListener("resize", follow);
  viewport.addEventListener("scroll", follow);
  page.addEventListener("scroll", follow);

  return () => {
    viewport.removeEventListener("resize", follow);
    viewport.removeEventListener("scroll", follow);
    page.removeEventListener("scroll", follow);
    root.style.removeProperty(heightVariable);
  };
}

export function useVisualViewport() {
  useEffect(() => {
    const viewport = window.visualViewport;
    if (!viewport) return undefined;
    return followVisualViewport(viewport, document.documentElement, window);
  }, []);
}
