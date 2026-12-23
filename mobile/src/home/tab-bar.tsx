import { ListChecks, MessageSquareText, Settings, type LucideIcon } from "lucide-react-native";
import { Pressable, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { floatingTabs, type HomeTab, homeTabs, homeTabTitles } from "@/home/home-tabs";
import type { TabBarProps } from "@/home/tab-bar-props";
import { cn } from "@/ui/cn";
import { useTokenColor } from "@/ui/use-token-color";

const tabIcons: Record<HomeTab, LucideIcon> = {
  bots: MessageSquareText,
  tasks: ListChecks,
  settings: Settings,
};

function TabButton(props: { tab: HomeTab; selected: boolean; onPress: () => void }) {
  const color = useTokenColor(props.selected ? "text-tab-foreground" : "text-tab-foreground-muted");
  const Icon = tabIcons[props.tab];
  return (
    <Pressable
      accessibilityRole="tab"
      accessibilityLabel={homeTabTitles[props.tab]}
      accessibilityState={{ selected: props.selected }}
      onPress={props.onPress}
      className="flex-1 self-stretch p-1"
    >
      <View
        className={cn(
          "flex-1 items-center justify-center rounded-full",
          props.selected && "bg-tab-indicator",
        )}
      >
        <Icon size={24} color={color} />
      </View>
    </Pressable>
  );
}

export function TabBar(props: TabBarProps) {
  const insets = useSafeAreaInsets();
  return (
    <View
      pointerEvents="box-none"
      className="absolute"
      style={{ left: floatingTabs.edge, bottom: insets.bottom + floatingTabs.bottom }}
    >
      <View
        accessibilityRole="tablist"
        className="flex-row rounded-full bg-tab-bar shadow-md"
        style={{ height: floatingTabs.height, width: homeTabs.length * floatingTabs.tabWidth }}
      >
        {homeTabs.map((tab) => (
          <TabButton
            key={tab}
            tab={tab}
            selected={props.selected === tab}
            onPress={() => props.onSelect(tab)}
          />
        ))}
      </View>
    </View>
  );
}
