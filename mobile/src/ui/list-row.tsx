import { ChevronRight, type LucideIcon } from "lucide-react-native";
import type { ReactNode } from "react";
import { type AccessibilityState, type LayoutChangeEvent, Pressable, View } from "react-native";

import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { useTokenColor } from "@/ui/use-token-color";

export interface ListRowProps {
  label: string;
  description?: string;
  value?: string;
  icon?: LucideIcon;
  leading?: ReactNode;
  trailing?: ReactNode;
  tone?: "default" | "danger";
  accessibilityLabel?: string;
  accessibilityState?: AccessibilityState;
  onLayout?: (event: LayoutChangeEvent) => void;
  onPress?: () => void;
  onLongPress?: () => void;
}

function RowLeading(props: ListRowProps) {
  const iconColor = useTokenColor(
    props.tone === "danger" ? "text-error-foreground" : "text-foreground",
  );
  const Icon = props.icon;
  if (Icon) {
    return (
      <View className="size-6 items-center justify-center">
        <Icon size={24} color={iconColor} />
      </View>
    );
  }
  return props.leading ?? null;
}

export function ListRow(props: ListRowProps) {
  const ripple = useTokenColor("bg-accent");
  const chevron = useTokenColor("text-muted-foreground");
  const actionable = Boolean(props.onPress || props.onLongPress);
  return (
    <Pressable
      accessibilityRole={actionable ? "button" : undefined}
      accessibilityLabel={
        props.accessibilityLabel ??
        [props.label, props.value, props.description].filter(Boolean).join(", ")
      }
      accessibilityState={props.accessibilityState}
      onLayout={props.onLayout}
      onPress={props.onPress}
      onLongPress={props.onLongPress}
      android_ripple={{ color: ripple }}
      className={cn(
        "flex-row items-center gap-4 px-4 py-3",
        props.description ? "min-h-18" : "min-h-14",
      )}
    >
      <RowLeading {...props} />
      <View className="min-w-0 flex-1 gap-1">
        <AppText
          numberOfLines={2}
          className={cn(
            "text-heading",
            props.tone === "danger" ? "text-error-foreground" : "text-foreground",
          )}
        >
          {props.label}
        </AppText>
        {props.description ? (
          <AppText numberOfLines={2} className="text-sm text-muted-foreground">
            {props.description}
          </AppText>
        ) : null}
      </View>
      {props.value ? (
        <AppText className="text-sm text-muted-foreground">{props.value}</AppText>
      ) : null}
      {props.trailing ?? (props.onPress ? <ChevronRight size={20} color={chevron} /> : null)}
    </Pressable>
  );
}
