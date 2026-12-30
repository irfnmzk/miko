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
import { serverLocation } from "@/workspaces/pairing-link";
import { type Workspace, useWorkspacesStore } from "@/workspaces/workspaces-store";

type Navigation = NativeStackNavigationProp<Routes, "Home">;

function WorkspaceRow(props: {
  workspace: Workspace;
  connected: boolean;
  selected: boolean;
  selectable: boolean;
  onSelect: (server: string) => void;
}) {
  const live = useLiveStore((state) => state.byServer[props.workspace.server]);
  const name = live?.workspaceName || props.workspace.name;
  const location = serverLocation(props.workspace.server);
  return (
    <ListRow
      icon={Monitor}
      label={name}
      description={location}
      value={props.selected ? "Selected" : props.connected ? undefined : "Not paired"}
      accessibilityLabel={
        props.selected
          ? `Current workspace ${name}. Location ${location}. Its settings are shown below.`
          : props.selectable
            ? `Select workspace ${name} at ${location}.`
            : `Saved workspace ${name}. Location ${location}. It isn't paired. Remove it from this phone or pair it again.`
      }
      accessibilityState={props.connected ? { selected: props.selected } : undefined}
      trailing={null}
      onPress={props.selectable ? () => props.onSelect(props.workspace.server) : undefined}
    />
  );
}

function RemoveWorkspaceRow(props: { workspace: Workspace }) {
  const live = useLiveStore((state) => state.byServer[props.workspace.server]);
  const name = live?.workspaceName || props.workspace.name;
  const location = serverLocation(props.workspace.server);
  return (
    <ListRow
      label="Remove from this phone"
      description={`${name} · ${location}`}
      accessibilityLabel={`Remove ${name} at ${location} from this phone`}
      tone="danger"
      trailing={null}
      onPress={() => confirmForgetWorkspace(props.workspace, name)}
    />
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
      {workspaces.length > 0 ? (
        <ListSection
          title={pairedWorkspaces.length > 1 ? "Choose a workspace" : "Workspace"}
          footer={
            activeWorkspace === undefined
              ? "Pair a workspace again or remove it from this phone."
              : pairedWorkspaces.length > 1
                ? "Choose the workspace whose settings you want to show."
                : "Settings for this workspace are shown below."
          }
        >
          {workspaces.map((workspace) => (
            <WorkspaceRow
              key={workspace.server}
              workspace={workspace}
              connected={connections[workspace.server] !== undefined}
              selected={workspace.server === activeWorkspace?.server}
              selectable={
                pairedWorkspaces.length > 1 &&
                connections[workspace.server] !== undefined &&
                workspace.server !== activeWorkspace?.server
              }
              onSelect={setSelectedServer}
            />
          ))}
        </ListSection>
      ) : null}
      {activeWorkspace ? (
        <WorkspaceSettingsMenu key={activeWorkspace.server} server={activeWorkspace.server} />
      ) : null}
      <ListSection
        title="Workspace management"
        footer={workspaces.length === 0 ? "Add a workspace to manage its settings." : undefined}
      >
        <ListRow
          icon={Plus}
          label="Add workspace"
          accessibilityLabel="Add a workspace"
          onPress={() => navigation.navigate("AddWorkspace")}
        />
        {workspaces.map((workspace) => (
          <RemoveWorkspaceRow key={workspace.server} workspace={workspace} />
        ))}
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
