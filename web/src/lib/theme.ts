import { type Appearance, useAppearanceStore } from "~/state/appearance-store";

const darkSchemeQuery = "(prefers-color-scheme: dark)";

export function isDarkAppearance(appearance: Appearance, systemIsDark: boolean): boolean {
  if (appearance === "system") return systemIsDark;
  return appearance === "dark";
}

const lightBarColor = "#f7f7f5";
const darkBarColor = "#000000";

export function barColor(isDark: boolean): string {
  return isDark ? darkBarColor : lightBarColor;
}

function applyBarColor(isDark: boolean) {
  for (const meta of document.querySelectorAll<HTMLMetaElement>('meta[name="theme-color"]')) {
    meta.content = barColor(isDark);
  }
}

function applyAppearance(isDark: boolean) {
  document.documentElement.classList.toggle("dark", isDark);
  document.documentElement.style.colorScheme = isDark ? "dark" : "light";
  applyBarColor(isDark);
}

export function followAppearance() {
  const mediaQuery = window.matchMedia(darkSchemeQuery);
  const apply = () =>
    applyAppearance(isDarkAppearance(useAppearanceStore.getState().appearance, mediaQuery.matches));
  apply();
  mediaQuery.addEventListener("change", apply);
  useAppearanceStore.subscribe(apply);
}
