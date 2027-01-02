import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import Constants from "expo-constants";
import { Plus, Share2 } from "lucide-react-native";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  type NativeScrollEvent,
  type NativeSyntheticEvent,
  Share,
  ScrollView,
  type ScrollViewInstance,
  View,
} from "react-native";

import type { AuthSession, HarnessCatalog, Me, Vault as VaultData } from "~/api/types";
import { amountText } from "~/features/harnesses/spend-format";
import { harnessRowLine } from "~/features/harnesses/harness-row-text";
import { connectionStatusView } from "~/features/connections/connection-status";
import { computerSize, computerStatusText } from "~/features/computers/computer-text";
import { groupComputers } from "~/features/computers/computer-groups";

import type { Connection } from "@/api/connection";
import { describeError } from "@/api/connection";
import {
  getMe,
  getVault,
  listMembers,
  listVaultActivity,
  listHarnesses,
  setAlwaysAllowSecrets,
} from "@/api/endpoints";
import {
  aboutMiko,
  getDollarSpending,
  listAuthSessions,
  listConnections,
  listMachines,
  makeInvite,
  makePairingCode,
  renameWorkspace,
  revokeAuthSession,
} from "@/settings/workspace-settings-api";
import { vaultTimestampText, workspaceBuiltText } from "@/settings/timestamp-text";
import { isNearActivityEnd } from "@/settings/vault-activity";
import {
  beginVaultActivityPage,
  failVaultActivityPage,
  finishVaultActivityPage,
  reconcileVaultActivity,
  type VaultActivityPageRequest,
  saveVaultActivityScroll,
  useVaultActivityStore,
  vaultActivityGeneration,
} from "@/settings/vault-activity-store";
import { sharePairingCode } from "./pairing-share";
import { AccountPage } from "@/settings/account-page";
import { useSettingsAction } from "@/settings/use-settings-action";
import { useSettingsRequest } from "@/settings/use-settings-request";
import {
  isOwner,
  shownPhoneSettingsSection,
  type PhoneSettingsSection,
} from "@/settings/workspace-settings";
import type { Routes } from "@/navigation/routes";
import { refreshWorkspaceSettings } from "@/live/live-store";
import { useLive } from "@/live/use-live";
import { AppText } from "@/ui/app-text";
import { Button } from "@/ui/button";
import { confirm } from "@/ui/dialog";
import { EmptyState } from "@/ui/empty-state";
import { ErrorLine } from "@/ui/error-line";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { ScreenFrame } from "@/ui/screen-frame";
import { SwitchRow } from "@/ui/switch-row";
import { TextFieldRow } from "@/ui/text-field-row";
import { ServerProvider, useConnection } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes, "WorkspaceSetting">;

const sectionTitles: Record<PhoneSettingsSection, string> = {
  account: "Account",
  members: "Members",
  connections: "Connections",
  vault: "Vault",
  computers: "Computers",
  harnesses: "Harnesses",
  devices: "Devices",
  about: "About",
};

function Loading(props: { label: string; loading: boolean; error: string }) {
  if (props.loading)
    return <EmptyState title={props.label} detail="Loading this workspace setting." />;
  if (props.error) return <EmptyState title="Couldn't load settings" detail={props.error} />;
  return null;
}

function AboutPage() {
  const connection = useConnection();
  const page = useSettingsRequest(() => aboutMiko(connection), null);
  if (page.value === null)
    return <Loading label="Reading about miko" loading={page.loading} error={page.error} />;
  const builtAt = workspaceBuiltText(page.value.builtAt);
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <ListSection title="Phone app">
        <ListRow label="Version" value={Constants.expoConfig?.version ?? "unknown"} />
      </ListSection>
      <ListSection title="Workspace">
        <ListRow label="Version" value={page.value.version} />
        <ListRow label="Commit" value={page.value.revision.slice(0, 12)} />
        <ListRow label="Built" value={builtAt} />
      </ListSection>
    </ScrollView>
  );
}

function DevicesPage() {
  const connection = useConnection();
  const sessions = useSettingsRequest(() => listAuthSessions(connection), [] as AuthSession[]);
  const action = useSettingsAction();
  async function pair() {
    await action.run(async () => {
      const pairing = await makePairingCode(connection);
      await sharePairingCode(connection.server, pairing);
    }, "Couldn't make a pairing code.");
  }
  function revoke(session: AuthSession) {
    confirm({
      title: `Sign out ${session.name}?`,
      message: "That device loses access to this workspace.",
      confirmText: "Sign out",
      destructive: true,
      onConfirm: () =>
        void action.run(async () => {
          await revokeAuthSession(connection, session.id);
          await sessions.refresh();
        }, "Couldn't sign out that device."),
    });
  }
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <View className="flex-row justify-end">
        <Button
          label="Pair another device"
          icon={Share2}
          busy={action.busy}
          onPress={() => void pair()}
        />
      </View>
      <ErrorLine message={action.error || sessions.error} />
      <ListSection title="Signed-in devices" footer="Share a pairing code with the new device.">
        {sessions.value.map((session) => (
          <ListRow
            key={session.id}
            label={session.name}
            description={`Last active ${session.lastSeenAt}`}
            value={session.current ? "This device" : undefined}
            onPress={session.current ? undefined : () => revoke(session)}
          />
        ))}
      </ListSection>
    </ScrollView>
  );
}

function HarnessesPage() {
  const connection = useConnection();
  const navigation = useNavigation<Navigation>();
  const harnesses = useSettingsRequest(() => listHarnesses(connection), [] as HarnessCatalog[]);
  const spending = useSettingsRequest(
    async () => {
      const catalogs = await listHarnesses(connection);
      return Promise.all(catalogs.map((harness) => getDollarSpending(connection, harness.id)));
    },
    [] as { total: number }[],
  );
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <ErrorLine message={harnesses.error || spending.error} />
      <ListSection title="Harnesses" footer="A harness runs your bots on a model.">
        {harnesses.value.map((harness, index) => (
          <ListRow
            key={harness.id}
            label={harness.name}
            description={[
              harnessRowLine(harness),
              spending.value[index] ? amountText("usd", spending.value[index].total) : "",
            ]
              .filter(Boolean)
              .join(" · ")}
            onPress={
              harness.id === "miko"
                ? undefined
                : () =>
                    navigation.navigate("WorkspaceSettingDetail", {
                      server: connection.server,
                      section: "harnesses",
                      id: harness.id,
                      title: harness.name,
                    })
            }
          />
        ))}
      </ListSection>
    </ScrollView>
  );
}

function ComputersPage(props: { owner: boolean; standalone: boolean }) {
  const connection = useConnection();
  const navigation = useNavigation<Navigation>();
  const machines = useSettingsRequest(() => listMachines(connection), []);
  const computers = useLive((live) => live.computers);
  const members = useSettingsRequest(() => listMembers(connection), []);
  const myId = useLive((live) => live.myId);
  const groups = groupComputers(machines.value, computers, myId, members.value);
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      {props.owner || props.standalone ? (
        <View className="flex-row flex-wrap justify-end gap-2">
          {props.standalone ? (
            <Button
              label="Add standalone computer"
              icon={Plus}
              onPress={() =>
                navigation.navigate("WorkspaceSettingDetail", {
                  server: connection.server,
                  section: "computers",
                  id: "standalone",
                  title: "Add standalone computer",
                })
              }
            />
          ) : null}
          {props.owner ? (
            <Button
              label="New computer"
              icon={Plus}
              onPress={() =>
                navigation.navigate("WorkspaceSettingDetail", {
                  server: connection.server,
                  section: "computers",
                  id: "new",
                  title: "New computer",
                })
              }
            />
          ) : null}
        </View>
      ) : null}
      <ErrorLine message={machines.error || members.error} />
      {groups.map((group) => (
        <ListSection key={group.id} title={group.label} footer={group.description || undefined}>
          {group.machine ? (
            <ListRow
              label="Machine"
              description={group.machine.host}
              onPress={() =>
                navigation.navigate("WorkspaceSettingDetail", {
                  server: connection.server,
                  section: "computers",
                  id: `machine:${group.machine?.id}`,
                  title: group.machine?.name ?? "Machine",
                })
              }
            />
          ) : null}
          {group.computers.map((computer) => (
            <ListRow
              key={computer.id}
              label={computer.name}
              description={[computerStatusText(computer), computerSize(computer), computer.problem]
                .filter(Boolean)
                .join(" · ")}
              onPress={() =>
                navigation.navigate("WorkspaceSettingDetail", {
                  server: connection.server,
                  section: "computers",
                  id: `computer:${computer.id}`,
                  title: computer.name,
                })
              }
            />
          ))}
        </ListSection>
      ))}
    </ScrollView>
  );
}

function MembersPage() {
  const connection = useConnection();
  const navigation = useNavigation<Navigation>();
  const me = useSettingsRequest(() => getMe(connection), null as Me | null);
  const members = useSettingsRequest(() => listMembers(connection), []);
  const action = useSettingsAction();
  if (me.value === null)
    return <Loading label="Reading members" loading={me.loading} error={me.error} />;
  async function invite() {
    await action.run(async () => {
      const pairing = await makeInvite(connection);
      await Share.share({
        message: `Join ${me.value?.workspaceName} with ${pairing.code}. This link expires ${pairing.expiresAt}.`,
      });
    }, "Couldn't make an invite.");
  }
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <ListSection title="Workspace" footer={action.error || undefined}>
        <TextFieldRow
          key={me.value.workspaceName}
          label="Workspace name"
          value={me.value.workspaceName}
          required
          maxLength={60}
          onSave={(name) =>
            void action.run(async () => {
              const renamed = await renameWorkspace(connection, name);
              me.setValue(renamed);
              refreshWorkspaceSettings(connection.server, renamed.workspaceName);
            }, "Couldn't rename this workspace.")
          }
        />
      </ListSection>
      <View className="flex-row justify-end">
        <Button label="Invite" icon={Share2} busy={action.busy} onPress={() => void invite()} />
      </View>
      <ListSection title="Members" footer={members.error || undefined}>
        {members.value.map((member) => (
          <ListRow
            key={member.id}
            label={member.name}
            description={member.role}
            value={member.me ? "You" : undefined}
            onPress={() =>
              navigation.navigate("WorkspaceSettingDetail", {
                server: connection.server,
                section: "members",
                id: member.id,
                title: member.name,
              })
            }
          />
        ))}
      </ListSection>
    </ScrollView>
  );
}

export function VaultPage() {
  const connection = useConnection();
  return <VaultActivityPage key={connection.token} connection={connection} />;
}

function VaultActivityPage(props: { connection: Connection }) {
  const { connection } = props;
  const navigation = useNavigation<Navigation>();
  const vault = useSettingsRequest(() => getVault(connection), null as VaultData | null);
  const activityState = useVaultActivityStore((state) => state.byServer[connection.server]);
  const bots = useLive((live) => live.bots);
  const vaultVersion = useLive((live) => live.vaultVersion);
  const action = useSettingsAction();
  const [activityStatus, setActivityStatus] = useState("");
  const activityStatusRequest = useRef<VaultActivityPageRequest | null>(null);
  const [, setRefreshLayoutVersion] = useState(0);
  const scrollView = useRef<ScrollViewInstance>(null);
  const scrollOffset = useRef(activityState?.scrollOffset ?? 0);
  const contentHeight = useRef<number | null>(null);
  const restoreScrollOffset = useRef(activityState?.scrollOffset ?? 0);
  const refreshGeneration = useRef(0);
  const refreshRequest = useRef<{
    generation: number;
    offset: number | null;
    activityIDs: Set<string>;
    vault: VaultData | null;
    applied: boolean;
  } | null>(null);
  const refreshLayout = useRef<{
    generation: number;
    offset: number;
    activityIDs: Set<string>;
    heights: Map<string, number>;
  } | null>(null);
  const activityGeneration = useRef(vaultActivityGeneration(connection.server));
  const userScrolling = useRef(false);
  const seenVaultVersion = useRef(vaultVersion);
  const activity = useMemo(
    () => activityState?.activity ?? vault.value?.activity ?? [],
    [activityState?.activity, vault.value],
  );

  useEffect(() => {
    if (vault.value !== null) {
      const reconciled = reconcileVaultActivity(
        connection.server,
        vault.value,
        activityGeneration.current,
      );
      if (activityStatusRequest.current !== null && reconciled?.pageStatus !== "loading") {
        activityStatusRequest.current = null;
        setActivityStatus("");
      }
    }
  }, [connection.server, vault.value]);

  useEffect(() => {
    if (seenVaultVersion.current === vaultVersion) return;
    seenVaultVersion.current = vaultVersion;
    const generation = refreshGeneration.current + 1;
    refreshGeneration.current = generation;
    refreshLayout.current = null;
    const offset =
      contentHeight.current !== null && scrollOffset.current !== 0 ? scrollOffset.current : null;
    const request = {
      generation,
      offset,
      activityIDs: new Set(activity.map((entry) => entry.id)),
      vault: vault.value,
      applied: false,
    };
    refreshRequest.current = request;
    void vault.refreshResult().then((applied) => {
      if (!applied || refreshRequest.current !== request || offset === null) return;
      request.applied = true;
      setRefreshLayoutVersion((version) => version + 1);
    });
  }, [activity, vault, vaultVersion]);

  useEffect(() => {
    const request = refreshRequest.current;
    if (
      request === null ||
      !request.applied ||
      request.offset === null ||
      vault.value === null ||
      vault.value === request.vault
    )
      return;
    const firstKnownActivity = vault.value.activity.findIndex((entry) =>
      request.activityIDs.has(entry.id),
    );
    const addedActivity = vault.value.activity.slice(
      0,
      firstKnownActivity === -1 ? vault.value.activity.length : firstKnownActivity,
    );
    refreshRequest.current = null;
    if (addedActivity.length === 0) return;
    refreshLayout.current = {
      generation: request.generation,
      offset: request.offset,
      activityIDs: new Set(addedActivity.map((entry) => entry.id)),
      heights: new Map(),
    };
    setRefreshLayoutVersion((version) => version + 1);
  }, [vault.value]);

  function layoutRefreshActivity(id: string, height: number) {
    const pending = refreshLayout.current;
    if (
      pending === null ||
      pending.generation !== refreshGeneration.current ||
      !pending.activityIDs.has(id) ||
      pending.heights.has(id)
    )
      return;
    pending.heights.set(id, height);
    if (pending.heights.size !== pending.activityIDs.size) return;
    const offset =
      pending.offset + [...pending.heights.values()].reduce((total, value) => total + value, 0);
    refreshLayout.current = null;
    scrollView.current?.scrollTo({ y: offset, animated: false });
    scrollOffset.current = offset;
    saveVaultActivityScroll(connection.server, offset);
    setRefreshLayoutVersion((version) => version + 1);
  }

  async function loadOlderActivity(): Promise<void> {
    const request = beginVaultActivityPage(connection.server);
    if (request === null) return;
    activityStatusRequest.current = request;
    setActivityStatus("Loading older activity.");
    try {
      const page = await listVaultActivity(connection, request.before);
      if (finishVaultActivityPage(connection.server, request, page) === "discarded") {
        if (activityStatusRequest.current === request) {
          activityStatusRequest.current = null;
          setActivityStatus("");
        }
        return;
      }
      if (activityStatusRequest.current !== request) return;
      activityStatusRequest.current = null;
      setActivityStatus(
        page.activity.length === 0
          ? "End of activity."
          : `Loaded ${page.activity.length} older activity ${page.activity.length === 1 ? "entry" : "entries"}.`,
      );
    } catch (failure) {
      const error = describeError(failure, "Couldn't load older activity.");
      if (failVaultActivityPage(connection.server, request, error) === "discarded") {
        if (activityStatusRequest.current === request) {
          activityStatusRequest.current = null;
          setActivityStatus("");
        }
        return;
      }
      if (activityStatusRequest.current !== request) return;
      activityStatusRequest.current = null;
      setActivityStatus("Couldn't load older activity. Retry is available.");
    }
  }

  function scrollActivity(event: NativeSyntheticEvent<NativeScrollEvent>) {
    const { contentOffset, contentSize, layoutMeasurement } = event.nativeEvent;
    scrollOffset.current = contentOffset.y;
    if (!userScrolling.current) return;
    if (isNearActivityEnd(contentOffset.y, layoutMeasurement.height, contentSize.height))
      void loadOlderActivity();
  }

  function finishDrag(event: NativeSyntheticEvent<NativeScrollEvent>) {
    scrollActivity(event);
    userScrolling.current = (event.nativeEvent.velocity?.y ?? 0) !== 0;
    if (!userScrolling.current) saveVaultActivityScroll(connection.server, scrollOffset.current);
  }

  function finishMomentum(event: NativeSyntheticEvent<NativeScrollEvent>) {
    scrollActivity(event);
    userScrolling.current = false;
    saveVaultActivityScroll(connection.server, scrollOffset.current);
  }

  function contentSized(_width: number, height: number) {
    contentHeight.current = height;
    if (restoreScrollOffset.current > 0) {
      scrollView.current?.scrollTo({ y: restoreScrollOffset.current, animated: false });
      restoreScrollOffset.current = 0;
    }
  }

  if (vault.value === null)
    return <Loading label="Reading vault" loading={vault.loading} error={vault.error} />;
  const hasOlderActivity = activityState?.hasOlderActivity ?? vault.value.hasOlderActivity;
  const loadingActivity = activityState?.pageStatus === "loading";
  const activityError = activityState?.pageStatus === "failed" ? activityState.pageError : "";
  return (
    <ScrollView
      ref={scrollView}
      contentContainerClassName="gap-6 px-4 pt-6 pb-10"
      onContentSizeChange={contentSized}
      onScroll={scrollActivity}
      onScrollBeginDrag={() => {
        userScrolling.current = true;
      }}
      onScrollEndDrag={finishDrag}
      onMomentumScrollEnd={finishMomentum}
      scrollEventThrottle={16}
    >
      <View className="flex-row justify-end">
        <Button
          label="Add secret"
          icon={Plus}
          onPress={() =>
            navigation.navigate("WorkspaceSettingDetail", {
              server: connection.server,
              section: "vault",
              id: "new",
              title: "New secret",
            })
          }
        />
      </View>
      <ErrorLine message={action.error} />
      <ListSection title="Secrets">
        {vault.value.secrets.map((secret) => {
          const lastUsed = vaultTimestampText(secret.lastUsedAt);
          return (
            <ListRow
              key={secret.id}
              label={secret.name}
              description={secret.site || secret.kind}
              value={lastUsed ? `Used ${lastUsed}` : undefined}
              onPress={() =>
                navigation.navigate("WorkspaceSettingDetail", {
                  server: connection.server,
                  section: "vault",
                  id: secret.id,
                  title: secret.name,
                })
              }
            />
          );
        })}
      </ListSection>
      <ListSection title="Always allow">
        {vault.value.bots.map((access) => {
          const bot = bots.find((known) => known.id === access.botId);
          return (
            <SwitchRow
              key={access.botId}
              label={bot?.name ?? access.botId}
              description="Let this bot use vault secrets without asking."
              on={access.alwaysAllow}
              disabled={action.busy}
              onChange={(alwaysAllow) =>
                void action.run(async () => {
                  await setAlwaysAllowSecrets(connection, access.botId, alwaysAllow);
                  await vault.refresh();
                }, "Couldn't update secret access.")
              }
            />
          );
        })}
      </ListSection>
      <ListSection title="Recent activity">
        {activity.map((use) => (
          <ListRow
            key={use.id}
            label={use.secretName}
            description={`${use.kind} · ${use.approval}`}
            value={vaultTimestampText(use.createdAt) || undefined}
            onLayout={(event) => layoutRefreshActivity(use.id, event.nativeEvent.layout.height)}
          />
        ))}
        {activity.length === 0 ? (
          <AppText className="px-4 py-3 text-sm text-muted-foreground">No recent activity.</AppText>
        ) : null}
        {activityStatus ? (
          <AppText
            accessibilityLiveRegion="polite"
            className="px-4 py-3 text-sm text-muted-foreground"
          >
            {activityStatus}
          </AppText>
        ) : null}
        {loadingActivity ? (
          <AppText
            accessibilityLiveRegion="polite"
            className="px-4 py-3 text-sm text-muted-foreground"
          >
            Loading older activity.
          </AppText>
        ) : null}
        {activityError ? (
          <View className="gap-2 px-4 py-3">
            <ErrorLine message={activityError} />
            <Button
              compact={false}
              label="Retry loading activity"
              accessibilityLabel="Retry loading older activity"
              onPress={() => void loadOlderActivity()}
            />
          </View>
        ) : null}
        {!hasOlderActivity && activity.length > 0 && !loadingActivity ? (
          <AppText
            accessibilityLiveRegion="polite"
            className="px-4 py-3 text-sm text-muted-foreground"
          >
            End of activity.
          </AppText>
        ) : null}
      </ListSection>
    </ScrollView>
  );
}

function ConnectionsPage() {
  const connection = useConnection();
  const navigation = useNavigation<Navigation>();
  const connections = useSettingsRequest(() => listConnections(connection), []);
  const sorted = connections.value.toSorted(
    (first, second) => Number(first.status === "connected") - Number(second.status === "connected"),
  );
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <View className="flex-row justify-end">
        <Button
          label="Add connection"
          icon={Plus}
          onPress={() =>
            navigation.navigate("WorkspaceSettingDetail", {
              server: connection.server,
              section: "connections",
              id: "new",
              title: "Add connection",
            })
          }
        />
      </View>
      <ListSection title="Connections" footer={connections.error || undefined}>
        {sorted.map((item) => (
          <ListRow
            key={item.id}
            label={item.title}
            description={`${item.domain} · ${connectionStatusView(item).text}`}
            onPress={() =>
              navigation.navigate("WorkspaceSettingDetail", {
                server: connection.server,
                section: "connections",
                id: item.id,
                title: item.title,
              })
            }
          />
        ))}
      </ListSection>
    </ScrollView>
  );
}

function SettingPage(props: {
  section: PhoneSettingsSection;
  owner: boolean;
  standalone: boolean;
}) {
  if (props.section === "account") return <AccountPage />;
  if (props.section === "about") return <AboutPage />;
  if (props.section === "devices") return <DevicesPage />;
  if (props.section === "harnesses") return <HarnessesPage />;
  if (props.section === "computers")
    return <ComputersPage owner={props.owner} standalone={props.standalone} />;
  if (props.section === "members") return <MembersPage />;
  if (props.section === "vault") return <VaultPage />;
  return <ConnectionsPage />;
}

function SettingGate(props: { section: PhoneSettingsSection }) {
  const connection = useConnection();
  const me = useSettingsRequest(() => getMe(connection), null);
  if (me.value === null) {
    return <Loading label="Reading settings" loading={me.loading} error={me.error} />;
  }
  if (
    shownPhoneSettingsSection(props.section, isOwner(me.value.role), me.value.hosting) !==
    props.section
  ) {
    return (
      <EmptyState
        title="Settings unavailable"
        detail="This setting is not available to your account."
      />
    );
  }
  return (
    <SettingPage
      section={props.section}
      owner={isOwner(me.value.role)}
      standalone={me.value.hosting.standaloneComputers}
    />
  );
}

export function WorkspaceSettingScreen() {
  const navigation = useNavigation();
  const { params } = useRoute<RouteProp<Routes, "WorkspaceSetting">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title={sectionTitles[params.section]} onBack={() => navigation.goBack()}>
        <SettingGate section={params.section} />
      </ScreenFrame>
    </ServerProvider>
  );
}
