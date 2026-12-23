import { requireNativeView } from "expo";
import {
  Keyboard,
  type NativeSyntheticEvent,
  processColor,
  View,
  type ViewProps,
} from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { floatingTabs, homeTabs, homeTabTitles, isHomeTab } from "@/home/home-tabs";
import type { TabBarProps } from "@/home/tab-bar-props";
import { useDark } from "@/ui/use-dark";
import { useTokenColor } from "@/ui/use-token-color";

interface NativeTabBarProps extends ViewProps {
  tabs: readonly string[];
  tabTitles: Readonly<Record<string, string>>;
  selectedTab: string;
  dark: boolean;
  containerColor: number;
  selectedColor: number;
  indicatorColor: number;
  unselectedColor: number;
  onTabSelected: (event: NativeSyntheticEvent<{ tab: string }>) => void;
}

const NativeTabBar = requireNativeView<NativeTabBarProps>("MikoTabBar");

function nativeColor(value: string): number {
  const color = processColor(value);
  return typeof color === "number" ? color : 0;
}

export function TabBar(props: TabBarProps) {
  const insets = useSafeAreaInsets();
  const dark = useDark();
  const container = useTokenColor("bg-tab-bar");
  const indicator = useTokenColor("bg-tab-indicator");
  const selected = useTokenColor("text-tab-foreground");
  const unselected = useTokenColor("text-tab-foreground-muted");
  const { edge, bottom, shadow, height, tabWidth } = floatingTabs;
  return (
    <View
      pointerEvents="box-none"
      style={{
        position: "absolute",
        left: edge - shadow,
        bottom: insets.bottom + bottom - shadow,
      }}
    >
      <NativeTabBar
        tabs={homeTabs}
        tabTitles={homeTabTitles}
        selectedTab={props.selected}
        dark={dark}
        containerColor={nativeColor(container)}
        indicatorColor={nativeColor(indicator)}
        selectedColor={nativeColor(selected)}
        unselectedColor={nativeColor(unselected)}
        onTabSelected={(event) => {
          Keyboard.dismiss();
          const tab = event.nativeEvent.tab;
          if (isHomeTab(tab)) props.onSelect(tab);
        }}
        style={{ width: homeTabs.length * tabWidth + 2 * shadow, height: height + 2 * shadow }}
      />
    </View>
  );
}
