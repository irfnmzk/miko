import Constants from "expo-constants";
import { useEffect } from "react";
import { AppState } from "react-native";

import { checkForUpdate } from "@/updates/check-for-update";
import { applyNativeStatus, resumeAfterPermission } from "@/updates/install-update";
import { updater } from "@/updates/updater";
import { useUpdatesStore } from "@/updates/updates-store";

const checkIntervalMs = 60 * 60 * 1000;

async function checkIfDue(): Promise<void> {
  const { checkedAt, phase } = useUpdatesStore.getState();
  if (phase !== "idle" || Date.now() - checkedAt < checkIntervalMs) return;
  useUpdatesStore.setState({ checkedAt: Date.now() });
  try {
    const available = await checkForUpdate(Constants.expoConfig?.version ?? "");
    useUpdatesStore.setState({ available });
  } catch {
    useUpdatesStore.setState({ checkedAt: 0 });
  }
}

function handleForeground(): void {
  resumeAfterPermission();
  void checkIfDue();
}

function watchForUpdates(): () => void {
  const stopStatus = updater.onStatus(applyNativeStatus);
  void checkIfDue();
  const subscription = AppState.addEventListener("change", (state) => {
    if (state === "active") handleForeground();
  });
  return () => {
    stopStatus();
    subscription.remove();
  };
}

export function useUpdateCheck(): void {
  useEffect(() => (__DEV__ || !updater.supported ? undefined : watchForUpdates()), []);
}
