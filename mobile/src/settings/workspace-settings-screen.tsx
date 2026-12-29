import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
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
import { ScrollView, View } from "react-native";

import { getMe } from "@/api/endpoints";
import type { Routes } from "@/navigation/routes";
import { isOwner, visiblePhoneSettingsSections } from "@/settings/workspace-settings";
import { useSettingsRequest } from "@/settings/use-settings-request";
import { EmptyState } from "@/ui/empty-state";
import { ErrorLine } from "@/ui/error-line";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { ScreenFrame } from "@/ui/screen-frame";
import { ServerProvider, useConnection } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes, "WorkspaceSettings">;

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

function WorkspaceSettingsBody() {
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
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <View className="px-4">
        <ErrorLine message={settings.error} />
      </View>
      <ListSection title={workspace.workspaceName} footer="Settings apply only to this workspace.">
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
    </ScrollView>
  );
}

export function WorkspaceSettingsScreen() {
  const navigation = useNavigation();
  const { params } = useRoute<RouteProp<Routes, "WorkspaceSettings">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title="Workspace settings" onBack={() => navigation.goBack()}>
        <WorkspaceSettingsBody />
      </ScreenFrame>
    </ServerProvider>
  );
}
