import { useSyncExternalStore } from "react";

export type Appearance = "light" | "dark";

export function currentAppearance(): Appearance {
  return document.documentElement.classList.contains("dark") ? "dark" : "light";
}

export function subscribeAppearance(onChange: () => void): () => void {
  const observer = new MutationObserver(onChange);
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });
  return () => observer.disconnect();
}

export function useAppearance(): Appearance {
  return useSyncExternalStore(subscribeAppearance, currentAppearance);
}
