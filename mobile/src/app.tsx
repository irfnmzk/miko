import { NavigationContainer } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { StatusBar } from "expo-status-bar";
import { View } from "react-native";
import { GestureHandlerRootView } from "react-native-gesture-handler";
import { KeyboardProvider } from "react-native-keyboard-controller";
import { SafeAreaProvider } from "react-native-safe-area-context";

import { BotScreen } from "@/bot/bot-screen";
import { BotSettingsScreen } from "@/bot-settings/bot-settings-screen";
import { ManageAccessScreen } from "@/bot-settings/manage-access-screen";
import { PictureScreen } from "@/bot-settings/picture-screen";
import { CreateBotScreen } from "@/bots/create-bot-screen";
import { ChatScreen } from "@/chat/chat-screen";
import { HomeScreen } from "@/home/home-screen";
import { LiveWorkspaces } from "@/live/live-workspaces";
import type { Routes } from "@/navigation/routes";
import { mainStackOptions } from "@/navigation/stack-options";
import { useAppReady } from "@/navigation/use-app-ready";
import { useNavigationTheme } from "@/navigation/use-navigation-theme";
import { ComputerScreen } from "@/options/computer-screen";
import { ModelScreen } from "@/options/model-screen";
import { PageScreen } from "@/pages/page-screen";
import { usePairingLinks } from "@/navigation/use-pairing-links";
import { ScreenScreen } from "@/screen/screen-screen";
import { AppearanceScreen } from "@/settings/appearance-screen";
import { ManageAlwaysAllowScreen } from "@/settings/manage-always-allow-screen";
import { WorkspaceSettingDetailScreen } from "@/settings/workspace-setting-detail-screen";
import { WorkspaceSettingScreen } from "@/settings/workspace-setting-screen";
import { WorkspaceSettingsScreen } from "@/settings/workspace-settings-screen";
import { TaskDraftScreen } from "@/tasks/task-draft-screen";
import { TasksScreen } from "@/tasks/tasks-screen";
import { DialogHost } from "@/ui/dialog";
import { useDark } from "@/ui/use-dark";
import { useUpdateCheck } from "@/updates/use-update-check";
import { AddWorkspaceScreen } from "@/workspaces/add-workspace-screen";
import { WorkspacesScreen } from "@/workspaces/workspaces-screen";

const Stack = createNativeStackNavigator<Routes>();

function Navigator() {
  const theme = useNavigationTheme();
  const links = usePairingLinks();
  return (
    <NavigationContainer ref={links.navigation} theme={theme}>
      <Stack.Navigator initialRouteName="Home" screenOptions={mainStackOptions}>
        <Stack.Screen name="Home" component={HomeScreen} />
        <Stack.Screen name="CreateBot" component={CreateBotScreen} />
        <Stack.Screen name="Chat" component={ChatScreen} />
        <Stack.Screen name="Tasks" component={TasksScreen} />
        <Stack.Screen name="TaskDraft" component={TaskDraftScreen} />
        <Stack.Screen name="Screen" component={ScreenScreen} />
        <Stack.Screen name="Bot" component={BotScreen} />
        <Stack.Screen name="BotSettings" component={BotSettingsScreen} />
        <Stack.Screen name="ManageBotAccess" component={ManageAccessScreen} />
        <Stack.Screen name="ManageAlwaysAllow" component={ManageAlwaysAllowScreen} />
        <Stack.Screen name="BotPicture" component={PictureScreen} />
        <Stack.Screen name="Model" component={ModelScreen} />
        <Stack.Screen name="Computer" component={ComputerScreen} />
        <Stack.Screen name="Page" component={PageScreen} />
        <Stack.Screen name="Workspaces" component={WorkspacesScreen} />
        <Stack.Screen name="WorkspaceSettings" component={WorkspaceSettingsScreen} />
        <Stack.Screen name="WorkspaceSetting" component={WorkspaceSettingScreen} />
        <Stack.Screen name="WorkspaceSettingDetail" component={WorkspaceSettingDetailScreen} />
        <Stack.Screen name="AddWorkspace" component={AddWorkspaceScreen} />
        <Stack.Screen name="Appearance" component={AppearanceScreen} />
      </Stack.Navigator>
    </NavigationContainer>
  );
}

function Root() {
  const ready = useAppReady();
  useUpdateCheck();
  const dark = useDark();
  if (!ready) return <View className="flex-1 bg-header" />;
  return (
    <>
      <StatusBar style={dark ? "light" : "dark"} />
      <LiveWorkspaces />
      <Navigator />
      <DialogHost />
    </>
  );
}

export function App() {
  return (
    <GestureHandlerRootView style={{ flex: 1 }}>
      <SafeAreaProvider>
        <KeyboardProvider>
          <Root />
        </KeyboardProvider>
      </SafeAreaProvider>
    </GestureHandlerRootView>
  );
}
