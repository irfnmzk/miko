import { useUniwind } from "uniwind";

export function useDark(): boolean {
  return useUniwind().theme === "dark";
}
