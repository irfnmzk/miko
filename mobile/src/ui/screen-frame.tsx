import type { ReactNode } from "react";
import { View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { AppBar } from "@/ui/app-bar";
import type { AppBarProps } from "@/ui/app-bar-props";
import { ScreenContent } from "@/ui/screen-content";

export function ScreenFrame(props: AppBarProps & { children: ReactNode; sheetClassName?: string }) {
  const insets = useSafeAreaInsets();
  return (
    <View className="flex-1 bg-header" style={{ paddingTop: insets.top }}>
      <AppBar
        title={props.title}
        brand={props.brand}
        onBack={props.onBack}
        actions={props.actions}
      />
      <ScreenContent className={props.sheetClassName}>{props.children}</ScreenContent>
    </View>
  );
}
