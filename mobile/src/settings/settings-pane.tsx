import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import Constants from "expo-constants";
import { Info, Monitor, Palette, Plus } from "lucide-react-native";
import { useState } from "react";
import { ScrollView } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { tabBarClearance } from "@/home/home-tabs";
import { useLiveStore } from "@/live/live-store";
import type { Routes } from "@/navigation/routes";
import { appearanceLabels, useAppearanceStore } from "@/settings/appearance-store";
import { WorkspaceSettingsMenu } from "@/settings/workspace-settings-menu";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { UpdateRow } from "@/updates/update-row";
import { confirmForgetWorkspace } from "@/workspaces/forget-workspace";
import { type Workspace, useWorkspacesStore } from "@/workspaces/workspaces-store";

type Navigation = NativeStackNavigationProp<Routes, "Home">;

function WorkspaceRow(props: {
  workspace: Workspace;
  connected: boolean;
  selected: boolean;
  onSelect: (server: string) => void;
}) {
  const live = useLiveStore((state) => state.byServer[props.workspace.server]);
  const name = live?.workspaceName || props.workspace.name;
  const description = props.selected
    ? "Workspace settings shown below."
    : props.connected
      ? "Select this workspace."
      : "This workspace isn't paired. Remove it from this phone or pair it again.";
  return (
    <>
      <ListRow
        icon={Monitor}
        label={name}
        description={description}
        value={props.selected ? "Selected" : props.connected ? undefined : "Not paired"}
        accessibilityLabel={
          props.selected
            ? `Selected workspace ${name}. Its settings are shown below.`
            : props.connected
              ? `Select ${name} as the active workspace`
              : `${name} isn't paired. Remove it from this phone or pair it again.`
        }
        trailing={null}
        onPress={props.connected ? () => props.onSelect(props.workspace.server) : undefined}
      />
      <ListRow
        label="Remove from this phone"
        description={name}
        accessibilityLabel={`Remove ${name} from this phone`}
        tone="danger"
        trailing={null}
        onPress={() => confirmForgetWorkspace(props.workspace, name)}
      />
    </>
  );
}

export function SettingsPane() {
  const navigation = useNavigation<Navigation>();
  const insets = useSafeAreaInsets();
  const [selectedServer, setSelectedServer] = useState<string>();
  const workspaces = useWorkspacesStore((state) => state.workspaces);
  const connections = useWorkspacesStore((state) => state.connections);
  const pairedWorkspaces = workspaces.filter(
    (workspace) => connections[workspace.server] !== undefined,
  );
  const activeWorkspace =
    pairedWorkspaces.find((workspace) => workspace.server === selectedServer) ??
    pairedWorkspaces[0];
  const appearance = useAppearanceStore((state) => state.appearance);
  return (
    <ScrollView
      contentContainerClassName="gap-6 px-4 pt-6"
      contentContainerStyle={{ paddingBottom: tabBarClearance(insets.bottom) }}
    >
      <ListSection
        title="Workspace"
        footer={
          workspaces.length === 0
            ? "Add a workspace to manage its settings."
            : activeWorkspace === undefined
              ? "Pair a workspace again or remove it from this phone."
              : "Choose a workspace to manage its settings, add another one, or remove one from this phone."
        }
      >
        {workspaces.map((workspace) => (
          <WorkspaceRow
            key={workspace.server}
            workspace={workspace}
            connected={connections[workspace.server] !== undefined}
            selected={workspace.server === activeWorkspace?.server}
            onSelect={setSelectedServer}
          />
        ))}
        <ListRow
          icon={Plus}
          label="Add workspace"
          accessibilityLabel="Add a workspace"
          onPress={() => navigation.navigate("AddWorkspace")}
        />
      </ListSection>
      {activeWorkspace ? (
        <WorkspaceSettingsMenu key={activeWorkspace.server} server={activeWorkspace.server} />
      ) : null}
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
