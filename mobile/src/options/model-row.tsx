import { Check } from "lucide-react-native";
import { Pressable, View } from "react-native";

import type { ModelPickerItem } from "~/features/composer/model-picker-items";

import { ProviderIcon } from "@/options/provider-icon";
import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { useTokenColor } from "@/ui/use-token-color";

export function ModelRow(props: {
  item: ModelPickerItem;
  selected: boolean;
  showHarness: boolean;
  onPress: () => void;
}) {
  const check = useTokenColor("text-primary");
  const { item } = props;
  const subtitle = [props.showHarness ? item.harnessName : "", item.creditMultiplier]
    .filter(Boolean)
    .join(" · ");
  return (
    <View
      className={cn(
        "mx-2 mb-0.5 min-h-14 flex-row items-center rounded-xl pr-3 pl-3",
        props.selected && "bg-grouped-card",
      )}
    >
      <Pressable
        accessibilityRole="radio"
        accessibilityLabel={[item.name, subtitle].filter(Boolean).join(", ")}
        accessibilityState={{ checked: props.selected }}
        onPress={props.onPress}
        className="min-h-12 min-w-0 flex-1 flex-row items-center gap-2 active:opacity-70"
      >
        <View className="w-4 items-center">
          {props.selected ? <Check size={16} color={check} /> : null}
        </View>
        {props.showHarness ? (
          <View className="w-5 shrink-0 items-center justify-center">
            <ProviderIcon harnessId={item.harnessId} logo={item.logo} size={20} />
          </View>
        ) : null}
        <View className="min-w-0 flex-1 py-1.5">
          <AppText
            numberOfLines={2}
            className={cn(
              "min-w-0 shrink text-base text-foreground",
              props.selected ? "font-semibold" : "font-medium",
            )}
          >
            {item.name}
          </AppText>
          {subtitle ? (
            <AppText numberOfLines={2} className="text-xs text-muted-foreground">
              {subtitle}
            </AppText>
          ) : null}
        </View>
      </Pressable>
    </View>
  );
}
