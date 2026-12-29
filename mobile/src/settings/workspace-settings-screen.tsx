import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import { ScrollView } from "react-native";

import type { Routes } from "@/navigation/routes";
import { WorkspaceSettingsMenu } from "@/settings/workspace-settings-menu";
import { ScreenFrame } from "@/ui/screen-frame";

export function WorkspaceSettingsScreen() {
  const navigation = useNavigation();
  const { params } = useRoute<RouteProp<Routes, "WorkspaceSettings">>();
  return (
    <ScreenFrame title="Workspace settings" onBack={() => navigation.goBack()}>
      <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
        <WorkspaceSettingsMenu server={params.server} />
      </ScrollView>
    </ScreenFrame>
  );
}
