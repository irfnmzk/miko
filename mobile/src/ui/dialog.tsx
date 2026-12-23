import { Alert } from "react-native";

import type { ConfirmRequest } from "@/ui/dialog-store";

export function confirm(request: ConfirmRequest): void {
  Alert.alert(request.title, request.message, [
    { text: "Cancel", style: "cancel" },
    {
      text: request.confirmText,
      style: request.destructive ? "destructive" : "default",
      onPress: request.onConfirm,
    },
  ]);
}

export function DialogHost() {
  return null;
}
