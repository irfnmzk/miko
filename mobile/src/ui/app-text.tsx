import { Text, type TextProps } from "react-native";

import { cn } from "@/ui/cn";

export type AppTextProps = TextProps & { className?: string };

export function AppText({ className, ...props }: AppTextProps) {
  return <Text className={cn("font-sans text-sm text-foreground", className)} {...props} />;
}
