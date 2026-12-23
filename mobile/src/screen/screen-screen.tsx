import { type RouteProp, useNavigation, useRoute } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { Hand, Keyboard, RotateCw } from "lucide-react-native";
import { useEffect } from "react";
import { View } from "react-native";
import { KeyboardAvoidingView } from "react-native-keyboard-controller";
import { SafeAreaView } from "react-native-safe-area-context";
import WebView from "react-native-webview";

import type { Routes } from "@/navigation/routes";
import { useBotScreen } from "@/screen/use-bot-screen";
import { AppText } from "@/ui/app-text";
import { Button } from "@/ui/button";
import { ErrorLine } from "@/ui/error-line";
import { ScreenFrame } from "@/ui/screen-frame";
import { ServerProvider } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes, "Screen">;

const stateLines = {
  loading: "Opening the screen…",
  connecting: "Connecting…",
  connected: "",
  disconnected: "The screen closed.",
};

export function ScreenScreen() {
  const navigation = useNavigation<Navigation>();
  const { params } = useRoute<RouteProp<Routes, "Screen">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title={`${params.name} · Screen`} onBack={() => navigation.goBack()}>
        <ScreenBody />
      </ScreenFrame>
    </ServerProvider>
  );
}

function ScreenBody() {
  const { params } = useRoute<RouteProp<Routes, "Screen">>();
  const screen = useBotScreen(params.botId);
  const { release } = screen;

  useEffect(() => release, [release]);

  return (
    <SafeAreaView edges={["bottom"]} style={{ flex: 1, backgroundColor: "#000" }}>
      <KeyboardAvoidingView behavior="padding" automaticOffset style={{ flex: 1 }}>
        <WebView<object>
          ref={screen.webView}
          source={{ uri: screen.url }}
          onMessage={screen.handleMessage}
          originWhitelist={[screen.url.split("/screen.html")[0] ?? "*"]}
          javaScriptEnabled
          keyboardDisplayRequiresUserAction={false}
          style={{ flex: 1, backgroundColor: "#000" }}
        />
        <View className="gap-2 bg-sheet px-4 py-3">
          {stateLines[screen.state] ? (
            <AppText className="text-xs text-muted-foreground">{stateLines[screen.state]}</AppText>
          ) : null}
          {screen.control && screen.state === "connected" ? (
            <AppText className="text-xs text-muted-foreground">
              Drag to move · tap to click · hold, then drag · two fingers to scroll or right-click
            </AppText>
          ) : null}
          <ErrorLine message={screen.error} />
          <View className="flex-row flex-wrap gap-2">
            <Button
              label={screen.control ? "Stop control" : "Take control"}
              icon={Hand}
              tone={screen.control ? "secondary" : "primary"}
              compact
              disabled={screen.state !== "connected"}
              onPress={screen.toggleControl}
            />
            {screen.control && screen.state === "connected" ? (
              <Button
                label={screen.typing ? "Hide keyboard" : "Keyboard"}
                icon={Keyboard}
                compact
                onPress={screen.toggleKeyboard}
              />
            ) : null}
            {screen.state === "disconnected" ? (
              <Button label="Reconnect" icon={RotateCw} compact onPress={screen.reconnect} />
            ) : null}
          </View>
        </View>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
