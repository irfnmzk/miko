import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { FileText, Image as ImageIcon, Maximize2, PanelsTopLeft } from "lucide-react-native";
import { Pressable, View } from "react-native";

import type { PageDirective } from "~/features/pages/page-directives";
import { type PageKind, pageSource, pageTitle } from "~/features/pages/page-source";

import { rawFileUrl } from "@/api/endpoints";
import type { Routes } from "@/navigation/routes";
import { PageView } from "@/pages/page-view";
import { AppText } from "@/ui/app-text";
import { useDark } from "@/ui/use-dark";
import { useTokenColor } from "@/ui/use-token-color";
import { useConnection } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes>;

const kindIcons: Record<PageKind, typeof FileText> = {
  html: PanelsTopLeft,
  image: ImageIcon,
  markdown: FileText,
};

const previewHeight = 340;

export function PageCard(props: { sessionId: string; page: PageDirective; version: string }) {
  const navigation = useNavigation<Navigation>();
  const connection = useConnection();
  const dark = useDark();
  const muted = useTokenColor("text-muted-foreground");
  const source = pageSource(props.page.file);
  if (source === null) {
    return (
      <AppText className="text-xs text-muted-foreground">{`Page not found: ${props.page.file}`}</AppText>
    );
  }
  const title = pageTitle(props.page, source);
  const query: Record<string, string> = { v: props.version };
  if (source.kind === "html") query.theme = dark ? "dark" : "light";
  const target = {
    url: rawFileUrl(connection, props.sessionId, source.path, query),
    kind: source.kind,
    title,
  };
  const open = () => navigation.navigate("Page", { server: connection.server, ...target });
  const Icon = kindIcons[source.kind];
  return (
    <View className="w-full gap-1.5 rounded-2xl border border-border bg-bot-message-surface p-1.5">
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`Open ${title}`}
        onPress={open}
        className="overflow-hidden rounded-xl border border-border"
        style={{ height: previewHeight }}
      >
        <View pointerEvents="none" style={{ flex: 1 }}>
          <PageView target={target} preview />
        </View>
      </Pressable>
      <View className="flex-row items-center gap-2 pb-0.5 pl-2">
        <Icon size={16} color={muted} />
        <AppText numberOfLines={1} className="min-w-0 flex-1 text-chat font-medium">
          {title}
        </AppText>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Open ${title}`}
          onPress={open}
          className="h-9 flex-row items-center gap-1.5 rounded-full border border-border px-3 active:bg-accent"
        >
          <Maximize2 size={14} color={muted} />
          <AppText className="text-sm font-medium">Open</AppText>
        </Pressable>
      </View>
    </View>
  );
}
