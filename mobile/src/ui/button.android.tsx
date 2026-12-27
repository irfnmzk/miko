import {
  Box,
  Button as ComposeButton,
  FilledTonalButton,
  Host,
  LoadingIndicator,
  Row,
  RNHostView,
  Text,
  TextButton,
} from "@expo/ui/jetpack-compose";
import { defaultMinSize, fillMaxWidth, size } from "@expo/ui/jetpack-compose/modifiers";
import { View } from "react-native";

import type { ButtonProps, ButtonTone } from "@/ui/button-props";
import { useDark } from "@/ui/use-dark";
import { useTokenColor } from "@/ui/use-token-color";

const containerClasses: Record<ButtonTone, string> = {
  primary: "bg-primary",
  secondary: "bg-accent",
  danger: "bg-error-surface",
  text: "bg-transparent",
};

const contentClasses: Record<ButtonTone, string> = {
  primary: "text-primary-foreground",
  secondary: "text-foreground",
  danger: "text-error-foreground",
  text: "text-primary",
};

const components = {
  primary: ComposeButton,
  secondary: FilledTonalButton,
  danger: ComposeButton,
  text: TextButton,
};

const iconSize = 18;

function ButtonIcon(props: ButtonProps & { color: string }) {
  const Icon = props.icon;
  if (props.busy) {
    return (
      <>
        <LoadingIndicator modifiers={[size(iconSize, iconSize)]} color={props.color} />
        <Box modifiers={[size(8, 1)]} />
      </>
    );
  }
  if (Icon === undefined) return null;
  return (
    <>
      <RNHostView matchContents modifiers={[size(iconSize, iconSize)]}>
        <View style={{ width: iconSize, height: iconSize }}>
          <Icon size={iconSize} color={props.color} />
        </View>
      </RNHostView>
      <Box modifiers={[size(8, 1)]} />
    </>
  );
}

export function Button(props: ButtonProps) {
  const tone = props.tone ?? "secondary";
  const container = useTokenColor(containerClasses[tone]);
  const content = useTokenColor(contentClasses[tone]);
  const muted = useTokenColor("text-muted-foreground");
  const disabledContainer = useTokenColor("bg-muted");
  const dark = useDark();
  const disabled = props.disabled === true || props.busy === true;
  const Component = components[tone];
  const minHeight = props.compact ? 40 : 48;
  const widthStyle = props.fullWidth
    ? { width: "100%" as const }
    : { alignSelf: "flex-start" as const };
  return (
    <View
      accessible
      accessibilityRole="button"
      accessibilityLabel={props.accessibilityLabel ?? props.label}
      accessibilityState={{ disabled, busy: props.busy === true }}
      accessibilityActions={[{ name: "activate" }]}
      onAccessibilityAction={() => {
        if (!disabled) props.onPress();
      }}
      style={[widthStyle, props.disabled === true && { opacity: 0.5 }]}
    >
      <View importantForAccessibility="no-hide-descendants">
        <Host
          colorScheme={dark ? "dark" : "light"}
          matchContents={props.fullWidth ? { vertical: true } : true}
          ignoreSafeAreaKeyboardInsets
          style={widthStyle}
        >
          <Component
            enabled={!disabled}
            onClick={props.onPress}
            modifiers={[
              defaultMinSize({ minHeight }),
              ...(props.fullWidth ? [fillMaxWidth()] : []),
            ]}
            colors={{
              containerColor: tone === "text" ? "#00000000" : container,
              contentColor: content,
              disabledContainerColor: tone === "text" ? "#00000000" : disabledContainer,
              disabledContentColor: muted,
            }}
          >
            <Row verticalAlignment="center">
              <ButtonIcon {...props} color={disabled ? muted : content} />
              <Text style={{ fontFamily: "Inter", fontSize: 14, fontWeight: "500" }}>
                {props.label}
              </Text>
            </Row>
          </Component>
        </Host>
      </View>
    </View>
  );
}
