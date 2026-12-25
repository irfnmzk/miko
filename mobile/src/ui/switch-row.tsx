import { Pressable, View } from "react-native";

import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { SwitchMark } from "@/ui/switch-mark";
import { useTokenColor } from "@/ui/use-token-color";

export function SwitchRow(props: {
  label: string;
  description?: string;
  on: boolean;
  disabled?: boolean;
  onChange: (on: boolean) => void;
}) {
  const ripple = useTokenColor("bg-accent");
  return (
    <Pressable
      accessibilityRole="switch"
      accessibilityLabel={[props.label, props.description].filter(Boolean).join(", ")}
      accessibilityState={{ checked: props.on, disabled: Boolean(props.disabled) }}
      disabled={props.disabled}
      onPress={() => props.onChange(!props.on)}
      android_ripple={{ color: ripple }}
      className={cn(
        "flex-row items-center gap-4 px-4 py-3",
        props.description ? "min-h-18" : "min-h-14",
      )}
    >
      <View className="min-w-0 flex-1 gap-1">
        <AppText numberOfLines={2} className="text-heading text-foreground">
          {props.label}
        </AppText>
        {props.description ? (
          <AppText className="text-sm text-muted-foreground">{props.description}</AppText>
        ) : null}
      </View>
      <SwitchMark on={props.on} disabled={props.disabled} />
    </Pressable>
  );
}
