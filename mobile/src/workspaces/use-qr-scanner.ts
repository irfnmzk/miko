import { useIsFocused } from "@react-navigation/native";
import { useCameraPermissions } from "expo-camera";
import { useRef } from "react";
import { Linking } from "react-native";

import { confirm } from "@/ui/dialog";

const rescanDelayMs = 600;

export function useQrScanner(onCode: (data: string) => Promise<void>) {
  const [permission, requestPermission] = useCameraPermissions();
  const focused = useIsFocused();
  const locked = useRef(false);
  const cameraActive = permission?.granted === true && focused;

  async function start(): Promise<void> {
    const result = await requestPermission();
    if (result.granted || result.canAskAgain) return;
    confirm({
      title: "Camera access needed",
      message: "Camera access is off for miko. Turn it on in Settings to scan the QR code.",
      confirmText: "Open Settings",
      onConfirm: () => void Linking.openSettings(),
    });
  }

  function scan(data: string): void {
    if (locked.current) return;
    locked.current = true;
    void onCode(data).finally(() => {
      setTimeout(() => {
        locked.current = false;
      }, rescanDelayMs);
    });
  }

  return { cameraActive, start, scan };
}
