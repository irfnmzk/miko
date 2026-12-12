const darkSchemeQuery = "(prefers-color-scheme: dark)";

function applyAppearance(isDark: boolean) {
  document.documentElement.classList.toggle("dark", isDark);
}

export function followSystemTheme() {
  const mediaQuery = window.matchMedia(darkSchemeQuery);
  applyAppearance(mediaQuery.matches);
  mediaQuery.addEventListener("change", (event) => applyAppearance(event.matches));
}
