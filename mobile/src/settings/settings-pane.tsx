import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import Constants from "expo-constants";
import { Info, Monitor, Palette } from "lucide-react-native";
import { ScrollView } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { tabBarClearance } from "@/home/home-tabs";
import { useLiveStore } from "@/live/live-store";
import type { Routes } from "@/navigation/routes";
import { appearanceLabels, useAppearanceStore } from "@/settings/appearance-store";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { UpdateRow } from "@/updates/update-row";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

type Navigation = NativeStackNavigationProp<Routes, "Home">;

export function SettingsPane() {
  const navigation = useNavigation<Navigation>();
  const insets = useSafeAreaInsets();
  const workspaces = useWorkspacesStore((state) => state.workspaces);
  const workspace = workspaces.length === 1 ? workspaces[0] : undefined;
  const workspaceName = useLiveStore((state) =>
    workspace === undefined
      ? ""
      : state.byServer[workspace.server]?.workspaceName || workspace.name,
  );
  const appearance = useAppearanceStore((state) => state.appearance);
  return (
    <ScrollView
      contentContainerClassName="gap-6 px-4 pt-6"
      contentContainerStyle={{ paddingBottom: tabBarClearance(insets.bottom) }}
    >
      <ListSection title="Workspace">
        <ListRow
          icon={Monitor}
          label="Workspace settings"
          description={
            workspaces.length === 0
              ? "Add a workspace to manage its settings."
              : workspaces.length === 1
                ? "Manage settings for this workspace."
                : "Choose a workspace to manage its settings."
          }
          value={workspaceName || undefined}
          accessibilityLabel={
            workspace === undefined
              ? workspaces.length === 0
                ? "Add a workspace to manage its settings"
                : "Choose a workspace to manage its settings"
              : `Open workspace settings for ${workspaceName}`
          }
          onPress={() => navigation.navigate("Workspaces")}
        />
      </ListSection>
      <ListSection title="General">
        <ListRow
          icon={Palette}
          label="Appearance"
          value={appearanceLabels[appearance]}
          onPress={() => navigation.navigate("Appearance")}
        />
      </ListSection>
      <ListSection title="About">
        <UpdateRow />
        <ListRow icon={Info} label="Version" value={Constants.expoConfig?.version ?? ""} />
      </ListSection>
    </ScrollView>
  );
}
