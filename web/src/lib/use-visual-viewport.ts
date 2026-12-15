import { useEffect } from "react";

const heightVariable = "--visual-viewport-height";

export function useVisualViewport() {
  useEffect(() => {
    const viewport = window.visualViewport;
    if (!viewport) return undefined;
    const root = document.documentElement;
    function follow() {
      if (!viewport) return;
      root.style.setProperty(heightVariable, `${viewport.height}px`);
      if (window.scrollY !== 0) window.scrollTo(0, 0);
    }
    follow();
    viewport.addEventListener("resize", follow);
    viewport.addEventListener("scroll", follow);
    window.addEventListener("scroll", follow);
    return () => {
      viewport.removeEventListener("resize", follow);
      viewport.removeEventListener("scroll", follow);
      window.removeEventListener("scroll", follow);
      root.style.removeProperty(heightVariable);
    };
  }, []);
}
