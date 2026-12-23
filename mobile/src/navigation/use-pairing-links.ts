import { useNavigationContainerRef } from "@react-navigation/native";
import * as Linking from "expo-linking";
import { useEffect } from "react";

import type { Routes } from "@/navigation/routes";
import { useAddWorkspace } from "@/workspaces/use-add-workspace";

export function usePairingLinks() {
  const navigation = useNavigationContainerRef<Routes>();
  const adding = useAddWorkspace(() => {
    if (navigation.isReady()) navigation.reset({ index: 0, routes: [{ name: "Home" }] });
  });
  const { add } = adding;

  useEffect(() => {
    function handle(url: string | null): void {
      if (url !== null && url.startsWith("miko://pair")) void add(url);
    }
    void Linking.getInitialURL().then(handle);
    const subscription = Linking.addEventListener("url", (event) => handle(event.url));
    return () => subscription.remove();
  }, [add]);

  return { navigation, error: adding.error };
}
