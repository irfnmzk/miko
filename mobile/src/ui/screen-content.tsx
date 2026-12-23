import type { ReactNode } from "react";
import { View } from "react-native";

import { cn } from "@/ui/cn";

export function ScreenContent(props: { children: ReactNode; className?: string }) {
  return (
    <View className="flex-1 bg-header">
      <View
        collapsable={false}
        className={cn("flex-1 overflow-hidden rounded-t-sheet bg-sheet", props.className)}
      >
        {props.children}
      </View>
    </View>
  );
}
