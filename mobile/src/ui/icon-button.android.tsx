import {
  FilledIconButton,
  FilledTonalIconButton,
  Host,
  IconButton as ComposeIconButton,
} from "@expo/ui/jetpack-compose";
import { semantics, size } from "@expo/ui/jetpack-compose/modifiers";
import { View } from "react-native";

import {
  type IconButtonProps,
  type IconButtonVariant,
  iconTintClasses,
} from "@/ui/icon-button-props";
import { useDark } from "@/ui/use-dark";
import { useTokenColor } from "@/ui/use-token-color";

const components: Record<IconButtonVariant, typeof ComposeIconButton> = {
  plain: ComposeIconButton,
  header: ComposeIconButton,
  primary: FilledIconButton,
  danger: FilledIconButton,
  tonal: FilledTonalIconButton,
};

const containerClasses: Record<IconButtonVariant, string> = {
  plain: "bg-transparent",
  header: "bg-transparent",
  primary: "bg-primary",
  danger: "bg-error",
  tonal: "bg-accent",
};

export function IconButton(props: IconButtonProps) {
  const variant = props.variant ?? "plain";
  const tint = useTokenColor(props.disabled ? "text-muted-foreground" : iconTintClasses[variant]);
  const container = useTokenColor(containerClasses[variant]);
  const disabledContainer = useTokenColor("bg-muted");
  const dark = useDark();
  const Component = components[variant];
  const Icon = props.icon;
  const buttonSize = props.size ?? (props.small ? 40 : 48);
  const iconSize = props.small ? 18 : 24;
  const filled = variant !== "plain" && variant !== "header";
  return (
    <View style={{ width: buttonSize, height: buttonSize }}>
      <Host
        colorScheme={dark ? "dark" : "light"}
        ignoreSafeAreaKeyboardInsets
        style={{ width: buttonSize, height: buttonSize }}
      >
        <Component
          onClick={props.onPress}
          enabled={props.disabled !== true}
          modifiers={[size(buttonSize, buttonSize), semantics({ contentDescription: props.label })]}
          colors={
            filled
              ? { containerColor: container, disabledContainerColor: disabledContainer }
              : undefined
          }
        >
          {null}
        </Component>
      </Host>
      <View
        importantForAccessibility="no-hide-descendants"
        pointerEvents="none"
        className="absolute inset-0 items-center justify-center"
      >
        <Icon size={iconSize} color={tint} />
      </View>
    </View>
  );
}
