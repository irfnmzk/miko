import type { ReactNode } from "react";
import { Pressable, View } from "react-native";

import type { SettledStatus } from "~/features/cards/card-labels";

import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";

export function CardShell(props: { text: string; note?: string; children?: ReactNode }) {
  return (
    <View className="w-[92%] gap-2.5 self-start rounded-2xl border border-border bg-bot-message-surface px-3.5 py-2.5">
      <AppText selectable className="text-chat">
        {props.text}
      </AppText>
      {props.note ? (
        <AppText className="text-xs text-muted-foreground">{props.note}</AppText>
      ) : null}
      {props.children}
    </View>
  );
}

const statusMarks: Record<SettledStatus["kind"], string> = {
  positive: "✓",
  negative: "✕",
  answered: "↳",
};

export function CardStatus(props: { status: SettledStatus }) {
  return (
    <AppText className="text-xs text-muted-foreground">
      {statusMarks[props.status.kind]} {props.status.text}
    </AppText>
  );
}

export function CardActions(props: { children: ReactNode }) {
  return <View className="flex-row flex-wrap gap-2">{props.children}</View>;
}

export function CardButton(props: {
  label: string;
  onPress: () => void;
  primary?: boolean;
  disabled?: boolean;
}) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={props.label}
      disabled={props.disabled}
      onPress={props.onPress}
      className={cn(
        "min-h-10 items-center justify-center rounded-full px-4 active:opacity-70",
        props.primary ? "bg-foreground" : "border border-border bg-background",
        props.disabled && "opacity-50",
      )}
    >
      <AppText
        className={cn("text-sm font-medium", props.primary ? "text-background" : "text-foreground")}
      >
        {props.label}
      </AppText>
    </Pressable>
  );
}
