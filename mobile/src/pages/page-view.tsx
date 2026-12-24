import { useState } from "react";
import { Image, Linking, ScrollView, View } from "react-native";
import WebView from "react-native-webview";

import { MarkdownText } from "@/chat/markdown-text";
import { useAuthHeaders } from "@/pages/use-auth-headers";
import { usePageText } from "@/pages/use-page-text";
import type { ViewerTarget } from "@/pages/viewer-kind";
import { AppText } from "@/ui/app-text";
import { Spinner } from "@/ui/spinner";

function originOf(url: string): string {
  const match = /^[a-z]+:\/\/[^/]+/i.exec(url);
  return match?.[0] ?? url;
}

function Missing(props: { title: string }) {
  return (
    <View className="flex-1 items-center justify-center p-4">
      <AppText className="text-center text-sm text-muted-foreground">
        {`Couldn't open ${props.title}. The bot may have moved or deleted it.`}
      </AppText>
    </View>
  );
}

function HtmlView(props: { target: ViewerTarget; preview: boolean }) {
  const headers = useAuthHeaders();
  const origin = originOf(props.target.url);
  return (
    <WebView
      source={{ uri: props.target.url, headers }}
      originWhitelist={[origin]}
      javaScriptEnabled
      scrollEnabled={!props.preview}
      onShouldStartLoadWithRequest={(request) => {
        if (request.url.startsWith(origin) || request.url === "about:blank") return true;
        void Linking.openURL(request.url);
        return false;
      }}
      style={{ flex: 1, backgroundColor: "transparent" }}
    />
  );
}

function ImageView(props: { target: ViewerTarget }) {
  const headers = useAuthHeaders();
  const [broken, setBroken] = useState(false);
  if (broken) return <Missing title={props.target.title} />;
  return (
    <Image
      source={{ uri: props.target.url, headers }}
      accessibilityLabel={props.target.title}
      resizeMode="contain"
      onError={() => setBroken(true)}
      style={{ flex: 1 }}
    />
  );
}

function MarkdownView(props: { target: ViewerTarget; preview: boolean }) {
  const page = usePageText(props.target.url, true);
  if (page.failed) return <Missing title={props.target.title} />;
  if (page.text === null) {
    return (
      <View className="flex-1 items-center justify-center">
        <Spinner />
      </View>
    );
  }
  return (
    <ScrollView scrollEnabled={!props.preview} contentContainerClassName="p-4">
      <MarkdownText text={page.text} />
    </ScrollView>
  );
}

export function PageView(props: { target: ViewerTarget; preview: boolean }) {
  if (props.target.kind === "html") return <HtmlView {...props} />;
  if (props.target.kind === "image") return <ImageView target={props.target} />;
  return <MarkdownView {...props} />;
}
