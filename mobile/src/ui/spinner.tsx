import { ActivityIndicator } from "react-native";

import { useTokenColor } from "@/ui/use-token-color";

export function Spinner(props: { size?: number; colorClass?: string }) {
  const color = useTokenColor(props.colorClass ?? "text-muted-foreground");
  return <ActivityIndicator color={color} size={props.size ?? 20} />;
}
