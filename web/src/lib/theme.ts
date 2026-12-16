import { type Appearance, useAppearanceStore } from "~/state/appearance-store";

const darkSchemeQuery = "(prefers-color-scheme: dark)";

export function isDarkAppearance(appearance: Appearance, systemIsDark: boolean): boolean {
  if (appearance === "system") return systemIsDark;
  return appearance === "dark";
}

function applyAppearance(isDark: boolean) {
  document.documentElement.classList.toggle("dark", isDark);
  document.documentElement.style.colorScheme = isDark ? "dark" : "light";
}

export function followAppearance() {
  const mediaQuery = window.matchMedia(darkSchemeQuery);
  const apply = () =>
    applyAppearance(isDarkAppearance(useAppearanceStore.getState().appearance, mediaQuery.matches));
  apply();
  mediaQuery.addEventListener("change", apply);
  useAppearanceStore.subscribe(apply);
}
