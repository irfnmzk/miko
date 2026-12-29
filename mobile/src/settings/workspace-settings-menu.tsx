import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import {
  CircleUserRound,
  Cpu,
  Info,
  Laptop,
  Plug,
  Server,
  Users,
  Vault,
} from "lucide-react-native";
import { View } from "react-native";

import { getMe } from "@/api/endpoints";
import type { Routes } from "@/navigation/routes";
import { isOwner, visiblePhoneSettingsSections } from "@/settings/workspace-settings";
import { useSettingsRequest } from "@/settings/use-settings-request";
import { EmptyState } from "@/ui/empty-state";
import { ErrorLine } from "@/ui/error-line";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { ServerProvider, useConnection } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes>;

const icons = {
  account: CircleUserRound,
  members: Users,
  connections: Plug,
  vault: Vault,
  computers: Server,
  harnesses: Cpu,
  devices: Laptop,
  about: Info,
};

function WorkspaceSettingsMenuContent() {
  const connection = useConnection();
  const settings = useSettingsRequest(() => getMe(connection), null);
  const navigation = useNavigation<Navigation>();
  if (settings.loading && settings.value === null) {
    return <EmptyState title="Reading settings" detail="Connecting to this workspace." />;
  }
  if (settings.value === null) {
    return (
      <EmptyState
        title="Settings unavailable"
        detail={settings.error || "Try again when this workspace is connected."}
      />
    );
  }
  const workspace = settings.value;
  const entries = visiblePhoneSettingsSections(isOwner(workspace.role), workspace.hosting);
  return (
    <>
      <View className="px-4">
        <ErrorLine message={settings.error} />
      </View>
      <ListSection
        title="Workspace settings"
        footer={`Settings apply only to ${workspace.workspaceName}.`}
      >
        {entries.map((entry) => (
          <ListRow
            key={entry.section}
            icon={icons[entry.section]}
            label={entry.label}
            accessibilityLabel={`Open ${entry.label} settings for ${workspace.workspaceName}`}
            onPress={() =>
              navigation.navigate("WorkspaceSetting", {
                server: connection.server,
                section: entry.section,
              })
            }
          />
        ))}
      </ListSection>
    </>
  );
}

export function WorkspaceSettingsMenu(props: { server: string }) {
  return (
    <ServerProvider server={props.server}>
      <WorkspaceSettingsMenuContent />
    </ServerProvider>
  );
}
