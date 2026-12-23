import { useResolveClassNames } from "uniwind";

export function useTokenColor(className: string): string {
  const style = useResolveClassNames(className);
  const color = style.color ?? style.backgroundColor;
  return typeof color === "string" ? color : "#888888";
}
