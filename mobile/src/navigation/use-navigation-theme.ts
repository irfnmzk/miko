import { DarkTheme, DefaultTheme, type Theme } from "@react-navigation/native";

import { useDark } from "@/ui/use-dark";
import { useTokenColor } from "@/ui/use-token-color";

export function useNavigationTheme(): Theme {
  const dark = useDark();
  const base = dark ? DarkTheme : DefaultTheme;
  const background = useTokenColor("bg-header");
  const card = useTokenColor("bg-header");
  const text = useTokenColor("text-foreground");
  const border = useTokenColor("bg-border");
  const primary = useTokenColor("text-primary");
  return { ...base, colors: { ...base.colors, background, card, text, border, primary } };
}
