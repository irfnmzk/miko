import type { ReactNode } from "react";
import { View } from "react-native";

import { AppText } from "@/ui/app-text";

export function EmptyState(props: { title: string; detail: string; action?: ReactNode }) {
  return (
    <View className="items-center gap-3 px-10 py-10">
      <AppText className="text-center text-title font-bold">{props.title}</AppText>
      <AppText className="text-center text-heading text-muted-foreground">{props.detail}</AppText>
      {props.action ? <View className="mt-6">{props.action}</View> : null}
    </View>
  );
}
