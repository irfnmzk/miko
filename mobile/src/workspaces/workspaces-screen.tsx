import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { Monitor, Plus } from "lucide-react-native";
import { ScrollView } from "react-native";

import { useLiveStore } from "@/live/live-store";
import type { Routes } from "@/navigation/routes";
import { confirm } from "@/ui/dialog";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { ScreenFrame } from "@/ui/screen-frame";
import { forgetWorkspace, useWorkspacesStore, type Workspace } from "@/workspaces/workspaces-store";

type Navigation = NativeStackNavigationProp<Routes, "Workspaces">;

function confirmForget(workspace: Workspace): void {
  confirm({
    title: `Remove ${workspace.name}?`,
    message: "This phone signs out of it.",
    confirmText: "Remove",
    destructive: true,
    onConfirm: () => void forgetWorkspace(workspace.server),
  });
}

function WorkspaceRow(props: { workspace: Workspace }) {
  const navigation = useNavigation<Navigation>();
  const live = useLiveStore((state) => state.byServer[props.workspace.server]);
  const status = live?.connected ? "Connected" : live?.error || "Connecting…";
  return (
    <>
      <ListRow
        icon={Monitor}
        label={props.workspace.name}
        description={`${status} · ${props.workspace.server}`}
        onPress={() =>
          navigation.navigate("WorkspaceSettings", {
            server: props.workspace.server,
            name: props.workspace.name,
          })
        }
        onLongPress={() => confirmForget(props.workspace)}
      />
      <ListRow
        label="Remove from this phone"
        description={props.workspace.name}
        accessibilityLabel={`Remove ${props.workspace.name} from this phone`}
        tone="danger"
        trailing={null}
        onPress={() => confirmForget(props.workspace)}
      />
    </>
  );
}

export function WorkspacesScreen() {
  const navigation = useNavigation<Navigation>();
  const workspaces = useWorkspacesStore((state) => state.workspaces);
  return (
    <ScreenFrame title="Workspaces" onBack={() => navigation.goBack()}>
      <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
        {workspaces.length > 0 ? (
          <ListSection
            title="Paired"
            footer="Tap a workspace for its settings. Use Remove from this phone to unpair it."
          >
            {workspaces.map((workspace) => (
              <WorkspaceRow key={workspace.server} workspace={workspace} />
            ))}
          </ListSection>
        ) : null}
        <ListSection>
          <ListRow
            icon={Plus}
            label="Add workspace"
            onPress={() => navigation.navigate("AddWorkspace")}
          />
        </ListSection>
      </ScrollView>
    </ScreenFrame>
  );
}
