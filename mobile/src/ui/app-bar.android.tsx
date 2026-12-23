import { Box, Host, RNHostView, Row, Text, TopAppBar } from "@expo/ui/jetpack-compose";
import { fillMaxWidth, height, size } from "@expo/ui/jetpack-compose/modifiers";
import { View } from "react-native";
import { ArrowLeft } from "lucide-react-native";

import { type AppBarProps, appBarHeight } from "@/ui/app-bar-props";
import { IconButton } from "@/ui/icon-button";
import { MikoLogo } from "@/ui/miko-logo";
import { useDark } from "@/ui/use-dark";
import { useTokenColor } from "@/ui/use-token-color";

const logoSize = 28;

export function AppBar(props: AppBarProps) {
  const container = useTokenColor("bg-header");
  const content = useTokenColor("text-header-foreground");
  const dark = useDark();
  return (
    <Host colorScheme={dark ? "dark" : "light"} style={{ width: "100%", height: appBarHeight }}>
      <TopAppBar
        windowInsets={{}}
        modifiers={[fillMaxWidth(), height(appBarHeight)]}
        colors={{
          containerColor: container,
          titleContentColor: content,
          navigationIconContentColor: content,
          actionIconContentColor: content,
        }}
      >
        <TopAppBar.Title>
          <Row verticalAlignment="center">
            {props.brand ? (
              <>
                <RNHostView matchContents modifiers={[size(logoSize, logoSize)]}>
                  <View style={{ width: logoSize, height: logoSize }}>
                    <MikoLogo size={logoSize} />
                  </View>
                </RNHostView>
                <Box modifiers={[size(10, 1)]} />
              </>
            ) : null}
            <Text
              maxLines={1}
              overflow="ellipsis"
              color={content}
              style={
                props.brand
                  ? { fontFamily: "Inter", fontSize: 26, fontWeight: "700" }
                  : { fontFamily: "Inter", fontSize: 21 }
              }
            >
              {props.title}
            </Text>
          </Row>
        </TopAppBar.Title>
        {props.onBack ? (
          <TopAppBar.NavigationIcon>
            <RNHostView matchContents>
              <IconButton icon={ArrowLeft} label="Back" onPress={props.onBack} variant="header" />
            </RNHostView>
          </TopAppBar.NavigationIcon>
        ) : null}
        {props.actions ? (
          <TopAppBar.Actions>
            <RNHostView matchContents>{props.actions}</RNHostView>
          </TopAppBar.Actions>
        ) : null}
      </TopAppBar>
    </Host>
  );
}
