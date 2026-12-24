import { ChevronDown } from "lucide-react-native";
import type { ReactNode } from "react";
import { Pressable, View } from "react-native";

import { AppText } from "@/ui/app-text";
import { useTokenColor } from "@/ui/use-token-color";

const iconSize = 18;

export function ComposerInlineControl(props: {
  accessibilityLabel: string;
  renderIcon: (size: number) => ReactNode;
  label: string;
  suffix?: string;
  onPress: () => void;
}) {
  const chevron = useTokenColor("text-muted-foreground");
  return (
    <View style={{ maxWidth: 220 }} className="min-w-0 shrink">
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={props.accessibilityLabel}
        onPress={props.onPress}
        className="h-11 flex-row items-center gap-2 rounded-xl px-2 active:bg-accent"
      >
        <View
          className="shrink-0 items-center justify-center"
          style={{ minWidth: iconSize, height: iconSize }}
        >
          {props.renderIcon(iconSize)}
        </View>
        <AppText numberOfLines={1} className="shrink text-sm font-medium text-foreground">
          {props.label}
        </AppText>
        {props.suffix ? (
          <AppText numberOfLines={1} className="shrink text-xs text-muted-foreground">
            {props.suffix}
          </AppText>
        ) : null}
        <ChevronDown size={12} color={chevron} />
      </Pressable>
    </View>
  );
}
