import type { ReactNode } from "react";
import { View } from "react-native";

import { AppText } from "@/ui/app-text";

export function ListSection(props: {
  title?: string;
  trailing?: ReactNode;
  footer?: string;
  children: ReactNode;
}) {
  return (
    <View className="gap-2">
      {props.title ? (
        <View className="flex-row items-center justify-between gap-3 px-4">
          <AppText className="shrink text-label font-medium text-muted-foreground">
            {props.title}
          </AppText>
          {props.trailing}
        </View>
      ) : null}
      <View className="overflow-hidden rounded-sheet bg-grouped-card">{props.children}</View>
      {props.footer ? (
        <AppText className="px-4 text-xs text-muted-foreground">{props.footer}</AppText>
      ) : null}
    </View>
  );
}
