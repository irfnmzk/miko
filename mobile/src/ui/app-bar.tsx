import { ArrowLeft } from "lucide-react-native";
import { View } from "react-native";

import { type AppBarProps, appBarHeight } from "@/ui/app-bar-props";
import { AppText } from "@/ui/app-text";
import { IconButton } from "@/ui/icon-button";
import { MikoLogo } from "@/ui/miko-logo";

export function AppBar(props: AppBarProps) {
  return (
    <View
      style={{ height: appBarHeight }}
      className="flex-row items-center gap-1 bg-header pr-2 pl-1"
    >
      {props.onBack ? (
        <IconButton icon={ArrowLeft} label="Back" onPress={props.onBack} variant="header" />
      ) : (
        <View className="w-3" />
      )}
      {props.brand ? (
        <View className="mr-2">
          <MikoLogo size={28} />
        </View>
      ) : null}
      <AppText
        numberOfLines={1}
        className={
          props.brand
            ? "flex-1 text-wordmark font-bold text-header-foreground"
            : "flex-1 text-title text-header-foreground"
        }
      >
        {props.title}
      </AppText>
      {props.actions ? <View className="flex-row items-center">{props.actions}</View> : null}
    </View>
  );
}
