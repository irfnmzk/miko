import { Pressable } from "react-native";

import { cn } from "@/ui/cn";
import {
  type IconButtonProps,
  type IconButtonVariant,
  iconTintClasses,
} from "@/ui/icon-button-props";
import { useTokenColor } from "@/ui/use-token-color";

const containerClasses: Record<IconButtonVariant, string> = {
  plain: "",
  header: "",
  primary: "rounded-full bg-primary",
  danger: "rounded-full bg-error",
  tonal: "rounded-full bg-accent",
};

export function IconButton(props: IconButtonProps) {
  const variant = props.variant ?? "plain";
  const color = useTokenColor(iconTintClasses[variant]);
  const Icon = props.icon;
  const buttonSize = props.size ?? (props.small ? 36 : 44);
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={props.label}
      accessibilityState={{ disabled: props.disabled === true, busy: props.busy === true }}
      disabled={props.disabled}
      onPress={props.onPress}
      hitSlop={8}
      style={props.size === undefined ? undefined : { width: buttonSize, height: buttonSize }}
      className={cn(
        "items-center justify-center active:opacity-70",
        props.size === undefined && (props.small ? "size-9" : "size-11"),
        containerClasses[variant],
        props.disabled && "opacity-40",
      )}
    >
      <Icon size={props.small ? 18 : 22} color={color} />
    </Pressable>
  );
}
