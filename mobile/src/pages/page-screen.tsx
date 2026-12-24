import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import { View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import type { Routes } from "@/navigation/routes";
import { PageView } from "@/pages/page-view";
import { ScreenFrame } from "@/ui/screen-frame";
import { ServerProvider } from "@/workspaces/server-context";

export function PageScreen() {
  const navigation = useNavigation();
  const { params } = useRoute<RouteProp<Routes, "Page">>();
  const insets = useSafeAreaInsets();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title={params.title} onBack={() => navigation.goBack()}>
        <View className="flex-1" style={{ paddingBottom: insets.bottom }}>
          <PageView target={params} preview={false} />
        </View>
      </ScreenFrame>
    </ServerProvider>
  );
}
