import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { CameraView, useCameraPermissions } from "expo-camera";
import { useRef } from "react";
import { View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";

import type { Routes } from "@/navigation/routes";
import { AppText } from "@/ui/app-text";
import { Button } from "@/ui/button";
import { ErrorLine } from "@/ui/error-line";
import { ScreenFrame } from "@/ui/screen-frame";
import { useAddWorkspace } from "@/workspaces/use-add-workspace";

type Navigation = NativeStackNavigationProp<Routes, "Pair">;

export function PairScreen() {
  const navigation = useNavigation<Navigation>();
  const [permission, requestPermission] = useCameraPermissions();
  const scanned = useRef(false);
  const adding = useAddWorkspace(() => navigation.popTo("Home"));

  function handleScan(data: string): void {
    if (scanned.current) return;
    scanned.current = true;
    void adding.add(data).finally(() => {
      scanned.current = false;
    });
  }

  function body() {
    if (permission === null) return <View className="flex-1 bg-black" />;
    if (!permission.granted) {
      return (
        <View className="flex-1 items-center justify-center gap-4 px-8">
          <AppText className="text-center text-sm text-muted-foreground">
            miko needs the camera to scan the pairing QR code.
          </AppText>
          <Button label="Allow camera" tone="primary" onPress={() => void requestPermission()} />
        </View>
      );
    }
    return (
      <View className="flex-1 bg-black">
        <CameraView
          style={{ flex: 1 }}
          facing="back"
          barcodeScannerSettings={{ barcodeTypes: ["qr"] }}
          onBarcodeScanned={adding.busy ? undefined : (result) => handleScan(result.data)}
        />
        <SafeAreaView
          edges={["bottom"]}
          style={{ position: "absolute", left: 0, right: 0, bottom: 0 }}
        >
          <View className="gap-2 bg-black/70 px-6 py-4">
            <AppText className="text-center text-sm text-white">
              {adding.status || "Point at the QR code in Settings → Devices on your desktop."}
            </AppText>
            <ErrorLine message={adding.error} />
          </View>
        </SafeAreaView>
      </View>
    );
  }

  return (
    <ScreenFrame title="Scan QR code" onBack={() => navigation.goBack()}>
      {body()}
    </ScreenFrame>
  );
}
