import { useFocusEffect } from "@react-navigation/native";
import { useCallback } from "react";
import { BackHandler } from "react-native";

import type { HomeTab } from "@/home/home-tabs";

export function useTabBack(selected: HomeTab, select: (tab: HomeTab) => void): void {
  useFocusEffect(
    useCallback(() => {
      if (selected === "bots") return undefined;
      const subscription = BackHandler.addEventListener("hardwareBackPress", () => {
        select("bots");
        return true;
      });
      return () => subscription.remove();
    }, [selected, select]),
  );
}
