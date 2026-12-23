import { useState } from "react";
import { View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { BotsPane } from "@/bots/bots-pane";
import { type HomeTab, homeTabs, homeTabTitles } from "@/home/home-tabs";
import { TabBar } from "@/home/tab-bar";
import { useTabBack } from "@/home/use-tab-back";
import { SettingsPane } from "@/settings/settings-pane";
import { TasksPane } from "@/tasks/tasks-pane";
import { AppBar } from "@/ui/app-bar";
import { cn } from "@/ui/cn";
import { ScreenContent } from "@/ui/screen-content";

const panes = {
  bots: BotsPane,
  tasks: TasksPane,
  settings: SettingsPane,
};

export function HomeScreen() {
  const insets = useSafeAreaInsets();
  const [selected, setSelected] = useState<HomeTab>("bots");
  useTabBack(selected, setSelected);
  return (
    <View className="flex-1 bg-header" style={{ paddingTop: insets.top }}>
      <AppBar
        title={selected === "bots" ? "miko" : homeTabTitles[selected]}
        brand={selected === "bots"}
      />
      <ScreenContent>
        {homeTabs.map((tab) => {
          const Pane = panes[tab];
          return (
            <View key={tab} className={cn("flex-1", tab !== selected && "hidden")}>
              <Pane />
            </View>
          );
        })}
      </ScreenContent>
      <TabBar selected={selected} onSelect={setSelected} />
    </View>
  );
}
