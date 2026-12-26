import { ActivityIndicator, Pressable } from "react-native";

import { AppText } from "@/ui/app-text";
import type { ButtonProps, ButtonTone } from "@/ui/button-props";
import { cn } from "@/ui/cn";
import { useTokenColor } from "@/ui/use-token-color";

const toneClasses: Record<ButtonTone, [string, string]> = {
  primary: ["bg-primary", "text-primary-foreground"],
  secondary: ["bg-card border border-border", "text-foreground"],
  danger: ["bg-error-surface", "text-error-foreground"],
  text: ["bg-transparent", "text-primary"],
};

export function Button(props: ButtonProps) {
  const [containerClass, labelClass] = toneClasses[props.tone ?? "secondary"];
  const disabled = props.disabled === true || props.busy === true;
  const iconColor = useTokenColor(labelClass);
  const Icon = props.icon;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={props.accessibilityLabel ?? props.label}
      accessibilityState={{ disabled, busy: props.busy === true }}
      disabled={disabled}
      onPress={props.onPress}
      className={cn(
        "flex-row items-center justify-center gap-2 rounded-full active:opacity-70",
        props.compact ? "min-h-10 px-4" : "min-h-12 px-6",
        props.fullWidth ? "w-full" : "self-start",
        containerClass,
        disabled && "opacity-50",
      )}
    >
      {props.busy ? <ActivityIndicator color={iconColor} /> : null}
      {!props.busy && Icon ? <Icon size={18} color={iconColor} /> : null}
      <AppText className={cn("text-center text-sm font-medium", labelClass)}>{props.label}</AppText>
    </Pressable>
  );
}
