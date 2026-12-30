import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { Monitor } from "lucide-react-native";
import { useEffect, useRef, useState } from "react";
import { ScrollView, View } from "react-native";

import { randomMascot } from "~/features/bots/mascot-parts";

import { describeError } from "@/api/connection";
import { createBot } from "@/api/endpoints";
import { createBotTargets, type CreateBotTarget } from "@/bots/create-bot-targets";
import { liveOf, upsertBot, useLiveStore } from "@/live/live-store";
import type { Routes } from "@/navigation/routes";
import { ErrorLine } from "@/ui/error-line";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { ScreenFrame } from "@/ui/screen-frame";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

type Navigation = NativeStackNavigationProp<Routes, "CreateBot">;

function WorkspaceRow(props: {
  target: CreateBotTarget;
  busyServer: string | null;
  onPress: (target: CreateBotTarget) => void;
}) {
  const { target } = props;
  const creating = props.busyServer === target.server;
  const waitingForCreation =
    props.busyServer !== null && target.availability === "ready" && !creating;
  const ready = target.availability === "ready" && props.busyServer === null;
  const targetName = target.disambiguator ? `${target.name}, ${target.disambiguator}` : target.name;
  const stateDescription = creating
    ? "Creating bot…"
    : waitingForCreation
      ? "Wait for the current bot to be created."
      : target.detail;
  const description = target.disambiguator
    ? `${stateDescription} · ${target.disambiguator}`
    : stateDescription;
  const accessibilityLabel = creating
    ? `Creating a bot in ${targetName}`
    : ready
      ? `Create a bot in ${targetName}`
      : `${targetName}. ${description}`;
  return (
    <ListRow
      icon={Monitor}
      label={target.name}
      description={description}
      accessibilityLabel={accessibilityLabel}
      onPress={ready ? () => props.onPress(target) : undefined}
    />
  );
}

function CreateBotBody() {
  const navigation = useNavigation<Navigation>();
  const workspaces = useWorkspacesStore((state) => state.workspaces);
  const connections = useWorkspacesStore((state) => state.connections);
  const byServer = useLiveStore((state) => state.byServer);
  const targets = createBotTargets(workspaces, connections, byServer);
  const [busyServer, setBusyServer] = useState<string | null>(null);
  const [error, setError] = useState("");
  const mounted = useRef(true);
  const creating = useRef(false);

  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);

  async function create(target: CreateBotTarget): Promise<void> {
    if (creating.current) return;
    const connection = connections[target.server];
    if (connection === undefined || target.selection === null) return;
    const workspaceLifecycleVersion = liveOf(target.server).workspaceLifecycleVersion;
    creating.current = true;
    setError("");
    setBusyServer(target.server);
    try {
      const bot = await createBot(connection, {
        name: "",
        picture: randomMascot(),
        ...target.selection,
      });
      if (liveOf(target.server).workspaceLifecycleVersion !== workspaceLifecycleVersion) {
        creating.current = false;
        if (mounted.current) setBusyServer(null);
        return;
      }
      upsertBot(target.server, bot);
      if (!mounted.current) return;
      navigation.replace("Chat", {
        server: target.server,
        sessionId: bot.sessionId,
        botId: bot.id,
        title: bot.name,
      });
    } catch (failure) {
      creating.current = false;
      if (!mounted.current) return;
      setError(describeError(failure, "Couldn't create a bot."));
      setBusyServer(null);
    }
  }

  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      {error ? (
        <View className="px-4">
          <ErrorLine message={error} />
        </View>
      ) : null}
      <ListSection
        title={targets.length === 1 ? "Create in this workspace" : "Choose a workspace"}
        footer="Only paired, connected workspaces within your bot limit that have an available model can create a bot."
      >
        {targets.map((target) => (
          <WorkspaceRow
            key={target.server}
            target={target}
            busyServer={busyServer}
            onPress={(chosen) => void create(chosen)}
          />
        ))}
      </ListSection>
    </ScrollView>
  );
}

export function CreateBotScreen() {
  const navigation = useNavigation<Navigation>();
  return (
    <ScreenFrame title="Create bot" onBack={() => navigation.goBack()}>
      <CreateBotBody />
    </ScreenFrame>
  );
}
