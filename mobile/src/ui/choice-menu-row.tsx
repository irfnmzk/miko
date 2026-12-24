import { ChevronDown } from "lucide-react-native";
import { View } from "react-native";

import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { useTokenColor } from "@/ui/use-token-color";

export function ChoiceMenuRow(props: { label: string; value: string; isLast?: boolean }) {
  const chevron = useTokenColor("text-muted-foreground");
  return (
    <View
      className={cn(
        "ml-4 min-h-12 flex-row items-center gap-2 py-2.5 pr-3.5",
        !props.isLast && "border-b border-border",
      )}
    >
      <AppText numberOfLines={1} className="shrink text-base text-foreground">
        {props.label}
      </AppText>
      <View className="grow" />
      <AppText numberOfLines={1} className="shrink text-sm text-muted-foreground">
        {props.value}
      </AppText>
      <ChevronDown size={12} color={chevron} />
    </View>
  );
}
