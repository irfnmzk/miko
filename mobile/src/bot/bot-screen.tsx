import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { FileText, Image as ImageIcon, PanelsTopLeft, Settings } from "lucide-react-native";
import { ScrollView, View } from "react-native";

import type { BotPage } from "~/api/types";
import { type PageKind, pageSource, pageTitle } from "~/features/pages/page-source";
import { chatTime } from "~/lib/chat-time";

import { rawFileUrl } from "@/api/endpoints";
import { RoutineRow, WatcherRow } from "@/bot/routine-rows";
import { useBotPages } from "@/bot/use-bot-pages";
import { useBotRoutines } from "@/bot/use-bot-routines";
import type { Routes } from "@/navigation/routes";
import { AppText } from "@/ui/app-text";
import { ErrorLine } from "@/ui/error-line";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { ScreenFrame } from "@/ui/screen-frame";
import { Spinner } from "@/ui/spinner";
import { useTokenColor } from "@/ui/use-token-color";
import { ServerProvider, useConnection } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes>;

const kindIcons: Record<PageKind, typeof FileText> = {
  html: PanelsTopLeft,
  image: ImageIcon,
  markdown: FileText,
};

function Placeholder(props: { text: string }) {
  return <AppText className="px-4 py-3 text-sm text-muted-foreground">{props.text}</AppText>;
}

function RoutinesSection(props: { botId: string; name: string }) {
  const actions = useBotRoutines(props.botId);
  const empty = actions.routines.length === 0 && actions.watchers.length === 0;
  return (
    <ListSection title="Routines">
      {actions.error ? (
        <View className="px-4 pt-3">
          <ErrorLine message={actions.error} />
        </View>
      ) : null}
      {!actions.loaded && empty ? (
        <View className="py-4">
          <Spinner />
        </View>
      ) : null}
      {actions.loaded && empty ? (
        <Placeholder
          text={`Nothing yet. Ask ${props.name} to do something on a schedule or tell you when something happens.`}
        />
      ) : null}
      {actions.routines.map((routine) => (
        <RoutineRow key={routine.id} routine={routine} actions={actions} />
      ))}
      {actions.watchers.map((watcher) => (
        <WatcherRow key={watcher.id} watcher={watcher} actions={actions} />
      ))}
    </ListSection>
  );
}

function PageRow(props: { page: BotPage }) {
  const navigation = useNavigation<Navigation>();
  const connection = useConnection();
  const muted = useTokenColor("text-muted-foreground");
  const source = pageSource(props.page.file);
  if (source === null) return null;
  const title = pageTitle({ file: props.page.file, title: props.page.title || null }, source);
  const Icon = kindIcons[source.kind];
  const origin = props.page.taskTitle ? `from ${props.page.taskTitle}` : "";
  return (
    <ListRow
      label={title}
      description={[origin, chatTime(props.page.shownAt)].filter(Boolean).join(" · ")}
      leading={<Icon size={20} color={muted} />}
      onPress={() =>
        navigation.navigate("Page", {
          server: connection.server,
          url: rawFileUrl(connection, props.page.sessionId, source.path),
          kind: source.kind,
          title,
        })
      }
    />
  );
}

function PagesSection(props: { botId: string }) {
  const pages = useBotPages(props.botId);
  return (
    <ListSection title="Pages">
      {pages === null ? (
        <View className="py-4">
          <Spinner />
        </View>
      ) : null}
      {pages?.length === 0 ? <Placeholder text="No pages yet." /> : null}
      {pages?.map((page) => (
        <PageRow key={`${page.sessionId}:${page.file}`} page={page} />
      ))}
    </ListSection>
  );
}

export function BotScreen() {
  const navigation = useNavigation<Navigation>();
  const { params } = useRoute<RouteProp<Routes, "Bot">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title={params.name} onBack={() => navigation.goBack()}>
        <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
          <ListSection>
            <ListRow
              label="Settings"
              icon={Settings}
              onPress={() => navigation.navigate("BotSettings", params)}
            />
          </ListSection>
          <RoutinesSection botId={params.botId} name={params.name} />
          <PagesSection botId={params.botId} />
        </ScrollView>
      </ScreenFrame>
    </ServerProvider>
  );
}
