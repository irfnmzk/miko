import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";

import type { Routes } from "@/navigation/routes";
import { Button } from "@/ui/button";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

type Navigation = NativeStackNavigationProp<Routes>;

export function WorkspaceSettingsAction(props: { server: string }) {
  const navigation = useNavigation<Navigation>();
  const workspace = useWorkspacesStore((state) => {
    if (state.connections[props.server] === undefined) return undefined;
    return state.workspaces.find((candidate) => candidate.server === props.server);
  });
  if (workspace === undefined) return null;
  return (
    <Button
      label="Open workspace settings"
      accessibilityLabel={`Open workspace settings for ${workspace.name}`}
      onPress={() => navigation.navigate("WorkspaceSettings", workspace)}
    />
  );
}
