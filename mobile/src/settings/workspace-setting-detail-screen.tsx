import * as Clipboard from "expo-clipboard";
import * as ExpoLinking from "expo-linking";
import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import { AppState, Linking, ScrollView, TextInput, View } from "react-native";
import { useEffect, useState } from "react";

import type { Computer, Member, StandaloneJoin, ToolRule } from "~/api/types";
import { ErrorBotsWorking, ErrorNeedsForce, ToolAllow, ToolAsk, ToolBlock } from "~/api/types";
import { composioUrl, suggestsComposio } from "~/features/connections/composio";
import { connectionStatusView } from "~/features/connections/connection-status";
import { isComputerName } from "~/features/computers/computer-form";
import { isCloud, limitsText } from "~/features/computers/machine-text";
import { deleteDescription } from "~/features/computers/delete-computer-text";
import { limitLine } from "~/features/harnesses/cli/limit-text";

import { ApiError, describeError } from "@/api/connection";
import { getMe, getVault, listComputers, listMembers } from "@/api/endpoints";
import {
  addAgentAccount,
  addComputer,
  addStandalone,
  addConnection,
  checkMachine,
  checkServer,
  connectionDetails,
  getCLIStatus,
  getSetup,
  getUsage,
  listMemberDevices,
  listMachines,
  makeSignInLink,
  reconnectConnection,
  removeAgentAccount,
  deleteSecret,
  saveSecret,
  removeComputer,
  removeConnection,
  removeMember,
  removeUnusedImages,
  renameComputer,
  setConnectionGrant,
  setMemberLimits,
  setToolRule,
  signInState,
  updateComputer,
} from "@/settings/workspace-settings-api";
import type { Routes } from "@/navigation/routes";
import { useLive } from "@/live/use-live";
import { Button } from "@/ui/button";
import { confirm } from "@/ui/dialog";
import { EmptyState } from "@/ui/empty-state";
import { ErrorLine } from "@/ui/error-line";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { ScreenFrame } from "@/ui/screen-frame";
import { SwitchRow } from "@/ui/switch-row";
import { TextFieldRow } from "@/ui/text-field-row";
import { AppText } from "@/ui/app-text";
import {
  isOwner,
  shownPhoneSettingsSection,
  type PhoneSettingsSection,
} from "@/settings/workspace-settings";
import { useSettingsAction } from "@/settings/use-settings-action";
import { useSettingsRequest } from "@/settings/use-settings-request";
import { ServerProvider, useConnection } from "@/workspaces/server-context";

function EntryField(props: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  secret?: boolean;
}) {
  return (
    <View className="gap-1 px-4 py-2">
      <AppText className="text-sm text-muted-foreground">{props.label}</AppText>
      <TextInput
        value={props.value}
        onChangeText={props.onChange}
        placeholder={props.placeholder}
        secureTextEntry={props.secret}
        autoCapitalize="none"
        autoCorrect={false}
        accessibilityLabel={props.label}
        className="min-h-10 rounded-lg bg-accent px-3 font-sans text-heading text-foreground"
      />
    </View>
  );
}

function DetailsLoading(props: { loading: boolean; error: string; label: string }) {
  if (props.loading)
    return <EmptyState title={props.label} detail="Loading this workspace setting." />;
  if (props.error) return <EmptyState title="Couldn't load settings" detail={props.error} />;
  return null;
}

function ComputerDetail(props: { id: string }) {
  const connection = useConnection();
  const navigation = useNavigation();
  const computers = useSettingsRequest(() => listComputers(connection), [] as Computer[]);
  const machines = useSettingsRequest(() => listMachines(connection), []);
  const action = useSettingsAction();
  const computer = computers.value.find((known) => known.id === props.id);
  const [cpus, setCpus] = useState<string | null>(null);
  const [memoryGb, setMemoryGb] = useState<string | null>(null);
  if (computer === undefined)
    return (
      <DetailsLoading
        label="Reading computer"
        loading={computers.loading}
        error={computers.error}
      />
    );
  const knownComputer = computer;
  const shownCpus = cpus ?? String(knownComputer.cpus);
  const shownMemoryGb = memoryGb ?? String(Number((knownComputer.memoryMb / 1024).toFixed(1)));
  async function saveSize() {
    const nextCpus = Number(shownCpus);
    const nextMemoryMb = Math.round(Number(shownMemoryGb) * 1024);
    if (
      !Number.isFinite(nextCpus) ||
      nextCpus <= 0 ||
      !Number.isFinite(nextMemoryMb) ||
      nextMemoryMb <= 0
    ) {
      action.setError("CPU and memory must both be positive numbers.");
      return;
    }
    await action.run(async () => {
      await updateComputer(connection, knownComputer.id, {
        cpus: nextCpus,
        memoryMb: nextMemoryMb,
      });
      await computers.refresh();
    }, "Couldn't resize this computer.");
  }
  async function remove(stopBots: boolean, force: boolean): Promise<void> {
    action.setError("");
    try {
      await removeComputer(connection, knownComputer.id, { stopBots, force });
      navigation.goBack();
    } catch (failure) {
      if (failure instanceof ApiError && failure.code === ErrorBotsWorking) {
        confirm({
          title: `Stop bots and delete ${knownComputer.name}?`,
          message: `${failure.message} Stopping cuts their current work short.`,
          confirmText: "Stop and delete",
          destructive: true,
          onConfirm: () => void remove(true, false),
        });
        return;
      }
      if (failure instanceof ApiError && failure.code === ErrorNeedsForce) {
        confirm({
          title: `Delete ${knownComputer.name} anyway?`,
          message: `${failure.message} Anything newer than the last save is lost.`,
          confirmText: "Delete anyway",
          destructive: true,
          onConfirm: () => void remove(false, true),
        });
        return;
      }
      action.setError(describeError(failure, "Couldn't delete this computer."));
    }
  }
  function askDelete() {
    confirm({
      title: `Delete ${knownComputer.name}?`,
      message: deleteDescription(knownComputer),
      confirmText: "Delete",
      destructive: true,
      onConfirm: () => void remove(false, false),
    });
  }
  return (
    <ScrollView
      contentContainerClassName="gap-6 px-4 pt-6 pb-10"
      keyboardShouldPersistTaps="handled"
    >
      <ErrorLine message={action.error} />
      <ListSection title="Computer">
        <TextFieldRow
          key={knownComputer.name}
          label="Name"
          value={knownComputer.name}
          required
          onSave={(name) =>
            void action.run(async () => {
              await renameComputer(connection, knownComputer.id, name);
              await computers.refresh();
            }, "Couldn't rename this computer.")
          }
        />
        <ListRow
          label="Runs on"
          value={
            machines.value.find((machine) => machine.id === knownComputer.machineId)?.name ??
            (knownComputer.pc ? "PC" : "Standalone")
          }
        />
      </ListSection>
      <ListSection title="Resize" footer="Changes take effect when this computer starts again.">
        <EntryField label="CPU" value={shownCpus} onChange={setCpus} placeholder="2" />
        <EntryField
          label="Memory in GB"
          value={shownMemoryGb}
          onChange={setMemoryGb}
          placeholder="4"
        />
      </ListSection>
      <Button label="Save size" busy={action.busy} onPress={() => void saveSize()} fullWidth />
      <ListSection>
        <ListRow
          label="Delete"
          tone="danger"
          onPress={action.busy ? undefined : askDelete}
          trailing={null}
        />
      </ListSection>
    </ScrollView>
  );
}

function NewComputer(props: { id: string }) {
  const connection = useConnection();
  const navigation = useNavigation();
  const machines = useSettingsRequest(() => listMachines(connection), []);
  const action = useSettingsAction();
  const [name, setName] = useState("");
  const [machineId, setMachineId] = useState(
    props.id.startsWith("machine:") ? props.id.slice(8) : "",
  );
  const [cpus, setCpus] = useState("2");
  const [memoryGb, setMemoryGb] = useState("4");
  const selectedMachine = machines.value.find((item) => item.id === machineId);
  const sized = !isCloud(selectedMachine);
  const sizedCPUs = Number(cpus);
  const sizedMemoryMb = Math.round(Number(memoryGb) * 1024);
  const size = sized ? { cpus: sizedCPUs, memoryMb: sizedMemoryMb } : { cpus: 0, memoryMb: 0 };
  async function create() {
    if (
      name.trim() === "" ||
      machineId === "" ||
      (sized && (sizedCPUs <= 0 || sizedMemoryMb <= 0))
    ) {
      action.setError(
        sized ? "Enter a name, machine, CPU and memory." : "Enter a name and machine.",
      );
      return;
    }
    await action.run(async () => {
      await addComputer(connection, { name: name.trim(), machineId, ...size });
      navigation.goBack();
    }, "Couldn't create this computer.");
  }
  return (
    <ScrollView
      contentContainerClassName="gap-6 px-4 pt-6 pb-10"
      keyboardShouldPersistTaps="handled"
    >
      <ErrorLine message={action.error || machines.error} />
      <ListSection title="Computer">
        <EntryField label="Name" value={name} onChange={setName} placeholder="research" />
        {sized ? (
          <>
            <EntryField label="CPU" value={cpus} onChange={setCpus} />
            <EntryField label="Memory in GB" value={memoryGb} onChange={setMemoryGb} />
          </>
        ) : null}
      </ListSection>
      <ListSection title="Machine">
        {machines.value.map((machine) => (
          <ListRow
            key={machine.id}
            label={machine.name}
            description={limitsText(machine.roomCpus, machine.roomMemoryMb)}
            value={machineId === machine.id ? "Selected" : undefined}
            onPress={() => setMachineId(machine.id)}
          />
        ))}
      </ListSection>
      <Button label="Create computer" busy={action.busy} onPress={() => void create()} fullWidth />
    </ScrollView>
  );
}

function StandaloneCommand(props: {
  label: string;
  command: string;
  copied: boolean;
  onCopy: () => Promise<void>;
}) {
  const actionLabel = props.copied
    ? `Copied ${props.label} command`
    : `Copy ${props.label} command`;
  return (
    <ListSection title={props.label}>
      <View className="gap-3 px-4 py-3">
        <AppText selectable className="font-mono text-xs text-foreground">
          {props.command}
        </AppText>
        <Button
          label={actionLabel}
          accessibilityLabel={actionLabel}
          onPress={() => void props.onCopy()}
        />
      </View>
    </ListSection>
  );
}

function StandaloneSetup() {
  const connection = useConnection();
  const action = useSettingsAction();
  const [name, setName] = useState("");
  const [join, setJoin] = useState<StandaloneJoin | null>(null);
  const [copied, setCopied] = useState("");

  async function start() {
    await action.run(async () => {
      setJoin(await addStandalone(connection, name.trim()));
    }, "Couldn't add the standalone computer.");
  }

  async function copy(label: string, command: string) {
    try {
      await Clipboard.setStringAsync(command);
      setCopied(label);
    } catch {
      action.setError("Couldn't copy the command.");
    }
  }

  if (join !== null) {
    return (
      <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
        <ErrorLine message={action.error} />
        <ListSection
          title={`Start ${join.computer.name}`}
          footer="Run one of these where the computer should run. The join token works once, for an hour."
        >
          <View className="px-4 py-3">
            <AppText className="text-sm text-muted-foreground">
              Choose the host runtime and copy its command.
            </AppText>
          </View>
        </ListSection>
        <StandaloneCommand
          label="Docker"
          command={join.docker}
          copied={copied === "Docker"}
          onCopy={() => copy("Docker", join.docker)}
        />
        <StandaloneCommand
          label="Podman"
          command={join.podman}
          copied={copied === "Podman"}
          onCopy={() => copy("Podman", join.podman)}
        />
        <StandaloneCommand
          label="Kubernetes"
          command={join.kubernetes}
          copied={copied === "Kubernetes"}
          onCopy={() => copy("Kubernetes", join.kubernetes)}
        />
      </ScrollView>
    );
  }

  return (
    <ScrollView
      contentContainerClassName="gap-6 px-4 pt-6 pb-10"
      keyboardShouldPersistTaps="handled"
    >
      <ErrorLine message={action.error} />
      <ListSection
        title="Computer"
        footer="A standalone computer runs on another host and connects to miko by itself."
      >
        <EntryField label="Name" value={name} onChange={setName} placeholder="laptop" />
      </ListSection>
      <Button
        label="Continue"
        busy={action.busy}
        disabled={!isComputerName(name)}
        onPress={() => void start()}
        fullWidth
      />
    </ScrollView>
  );
}

function MachineDetail(props: { id: string }) {
  const connection = useConnection();
  const machines = useSettingsRequest(() => listMachines(connection), []);
  const action = useSettingsAction();
  const machine = machines.value.find((item) => item.id === props.id);
  if (machine === undefined)
    return (
      <DetailsLoading label="Reading machine" loading={machines.loading} error={machines.error} />
    );
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <ErrorLine message={action.error} />
      <ListSection title="Machine">
        <ListRow label="Address" value={machine.host} />
        <ListRow label="Capacity" value={limitsText(machine.cpus, machine.memoryMb)} />
      </ListSection>
      <ListSection title="Maintenance">
        <ListRow
          label="Check"
          description="Check whether this machine is online."
          onPress={
            action.busy
              ? undefined
              : () =>
                  void action.run(async () => {
                    const result = await checkMachine(connection, machine.id);
                    action.setError(result.message);
                  }, "Couldn't check this machine.")
          }
        />
        <ListRow
          label="Remove old images"
          description="Remove computer images this machine no longer uses."
          tone="danger"
          onPress={
            action.busy
              ? undefined
              : () =>
                  void action.run(
                    () => removeUnusedImages(connection, machine.id),
                    "Couldn't remove old images.",
                  )
          }
        />
      </ListSection>
    </ScrollView>
  );
}

function MemberDetail(props: { id: string }) {
  const connection = useConnection();
  const navigation = useNavigation();
  const members = useSettingsRequest(() => listMembers(connection), [] as Member[]);
  const devices = useSettingsRequest(() => listMemberDevices(connection, props.id), []);
  const action = useSettingsAction();
  const member = members.value.find((item) => item.id === props.id);
  if (member === undefined)
    return (
      <DetailsLoading label="Reading member" loading={members.loading} error={members.error} />
    );
  const knownMember = member;
  const limits = knownMember.limits;
  function updateLimit(
    field: "bots" | "computers" | "cpus" | "memoryMb" | "storageMb",
    text: string,
  ) {
    if (!limits) return;
    const value = Number(text);
    if (!Number.isFinite(value) || value < 0) return;
    void action.run(async () => {
      await setMemberLimits(connection, knownMember.id, { ...limits, [field]: value });
      await members.refresh();
    }, "Couldn't update member limits.");
  }
  function updateSpend(unit: string, text: string) {
    if (!limits) return;
    const value = Number(text);
    if (!Number.isFinite(value) || value < 0) return;
    void action.run(async () => {
      await setMemberLimits(connection, knownMember.id, {
        ...limits,
        spend: { ...limits.spend, [unit]: value },
      });
      await members.refresh();
    }, "Couldn't update member limits.");
  }
  function remove() {
    confirm({
      title: `Remove ${knownMember.name}?`,
      message: "This member loses access to the workspace.",
      confirmText: "Remove",
      destructive: true,
      onConfirm: () =>
        void action.run(async () => {
          await removeMember(connection, knownMember.id);
          navigation.goBack();
        }, "Couldn't remove this member."),
    });
  }
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <ErrorLine message={action.error || devices.error} />
      <ListSection title="Sign in">
        <ListRow
          label="Share sign-in link"
          onPress={() =>
            void action.run(async () => {
              const link = await makeSignInLink(connection, knownMember.id);
              const { Share } = await import("react-native");
              await Share.share({
                message: `Sign in with ${link.code}. This link expires ${link.expiresAt}.`,
              });
            }, "Couldn't make a sign-in link.")
          }
        />
        {devices.value.map((device) => (
          <ListRow
            key={device.id}
            label={device.name}
            description={`Last active ${device.lastSeenAt}`}
          />
        ))}
      </ListSection>
      {limits ? (
        <ListSection title="Limits">
          <TextFieldRow
            label="Bots"
            value={String(limits.bots)}
            onSave={(value) => updateLimit("bots", value)}
          />
          <TextFieldRow
            label="Computers"
            value={String(limits.computers)}
            onSave={(value) => updateLimit("computers", value)}
          />
          <TextFieldRow
            label="CPU"
            value={String(limits.cpus)}
            onSave={(value) => updateLimit("cpus", value)}
          />
          <TextFieldRow
            label="Memory MB"
            value={String(limits.memoryMb)}
            onSave={(value) => updateLimit("memoryMb", value)}
          />
          <TextFieldRow
            label="Storage MB"
            value={String(limits.storageMb)}
            onSave={(value) => updateLimit("storageMb", value)}
          />
          {Object.entries(limits.spend).map(([unit, amount]) => (
            <TextFieldRow
              key={unit}
              label={`${unit} limit`}
              value={String(amount)}
              onSave={(value) => updateSpend(unit, value)}
            />
          ))}
        </ListSection>
      ) : null}
      {!knownMember.me ? (
        <ListSection>
          <ListRow label="Remove member" tone="danger" trailing={null} onPress={remove} />
        </ListSection>
      ) : null}
    </ScrollView>
  );
}

function SecretDetail(props: { id: string }) {
  const connection = useConnection();
  const navigation = useNavigation();
  const vault = useSettingsRequest(() => getVault(connection), null);
  const action = useSettingsAction();
  const editing = vault.value?.secrets.find((secret) => secret.id === props.id);
  const [name, setName] = useState<string | null>(null);
  const [value, setValue] = useState("");
  const shownName = name ?? editing?.name ?? "";
  async function save() {
    if (shownName.trim() === "" || (props.id === "new" && value === "")) {
      action.setError("Enter a secret name and value.");
      return;
    }
    await action.run(async () => {
      await saveSecret(connection, {
        name: shownName.trim(),
        fields:
          editing === undefined
            ? [{ name: "value", file: false, value, keep: false }]
            : editing.fields.map((field) => ({
                name: field.name,
                file: field.file,
                value: editing.fields.length === 1 && !field.file ? value : "",
                keep: editing.fields.length !== 1 || field.file || value === "",
              })),
      });
      navigation.goBack();
    }, "Couldn't save this secret.");
  }
  function remove() {
    if (!editing) return;
    confirm({
      title: `Delete ${editing.name}?`,
      message: "This secret is removed from the vault.",
      confirmText: "Delete",
      destructive: true,
      onConfirm: () =>
        void action.run(async () => {
          await deleteSecret(connection, editing.id);
          navigation.goBack();
        }, "Couldn't delete this secret."),
    });
  }
  if (vault.value === null)
    return <DetailsLoading label="Reading secret" loading={vault.loading} error={vault.error} />;
  return (
    <ScrollView
      contentContainerClassName="gap-6 px-4 pt-6 pb-10"
      keyboardShouldPersistTaps="handled"
    >
      <ErrorLine message={action.error} />
      <ListSection title="Secret">
        <EntryField label="Name" value={shownName} onChange={setName} placeholder="API key" />
        <EntryField
          label="Value"
          value={value}
          onChange={setValue}
          placeholder={editing ? "Leave blank to keep the saved value" : "Secret value"}
          secret
        />
      </ListSection>
      <Button label="Save secret" busy={action.busy} onPress={() => void save()} fullWidth />
      {editing ? (
        <ListSection>
          <ListRow label="Delete" tone="danger" trailing={null} onPress={remove} />
        </ListSection>
      ) : null}
    </ScrollView>
  );
}

function useOAuthCompletion(signInId: string, onDone: () => Promise<void>) {
  const connection = useConnection();
  useEffect(() => {
    if (signInId === "") return () => {};
    const subscription = AppState.addEventListener("change", (state) => {
      if (state !== "active") return;
      void signInState(connection, signInId).then(async (status) => {
        if (status.status === "finished") await onDone();
      });
    });
    return () => subscription.remove();
  }, [connection, onDone, signInId]);
}

function ConnectionDetail(props: { id: string }) {
  const connection = useConnection();
  const navigation = useNavigation();
  const details = useSettingsRequest(() => connectionDetails(connection, props.id), null);
  const action = useSettingsAction();
  const bots = useLive((live) => live.bots);
  const [signInId, setSignInId] = useState("");
  useOAuthCompletion(signInId, details.refresh);
  if (details.value === null)
    return (
      <DetailsLoading label="Reading connection" loading={details.loading} error={details.error} />
    );
  const current = details.value;
  async function reconnect() {
    await action.run(async () => {
      const response = await reconnectConnection(
        connection,
        current.connection.id,
        ExpoLinking.createURL("settings"),
      );
      if (response.authorizeUrl) await Linking.openURL(response.authorizeUrl);
      setSignInId(response.signInId ?? "");
      await details.refresh();
    }, "Couldn't reconnect this service.");
  }
  function remove() {
    confirm({
      title: `Remove ${current.connection.title}?`,
      message: "Bots lose access to this connection.",
      confirmText: "Remove",
      destructive: true,
      onConfirm: () =>
        void action.run(async () => {
          await removeConnection(connection, current.connection.id);
          navigation.goBack();
        }, "Couldn't remove this connection."),
    });
  }
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <ErrorLine message={action.error || details.error} />
      <ListSection
        title={current.connection.title}
        footer={`${current.connection.domain} · ${connectionStatusView(current.connection).text}`}
      >
        <ListRow label="Reconnect" onPress={action.busy ? undefined : () => void reconnect()} />
      </ListSection>
      <ListSection title="Bots">
        {bots.map((bot) => (
          <SwitchRow
            key={bot.id}
            label={bot.name}
            on={current.connection.botIds.includes(bot.id)}
            disabled={action.busy}
            onChange={(granted) =>
              void action.run(async () => {
                await setConnectionGrant(connection, current.connection.id, bot.id, granted);
                await details.refresh();
              }, "Couldn't update bot access.")
            }
          />
        ))}
      </ListSection>
      <ListSection title="Tools">
        {current.tools.map((tool) => (
          <ToolRow
            key={tool.name}
            tool={tool}
            onChange={(rule) =>
              void action.run(async () => {
                await setToolRule(connection, current.connection.id, tool.name, rule);
                await details.refresh();
              }, "Couldn't update tool access.")
            }
          />
        ))}
      </ListSection>
      <ListSection>
        <ListRow label="Remove" tone="danger" trailing={null} onPress={remove} />
      </ListSection>
    </ScrollView>
  );
}

function ToolRow(props: {
  tool: { name: string; title: string; description: string; rule: ToolRule };
  onChange: (rule: ToolRule) => void;
}) {
  return (
    <View className="gap-2 px-4 py-3">
      <AppText className="text-heading">{props.tool.title}</AppText>
      <AppText className="text-sm text-muted-foreground">{props.tool.description}</AppText>
      <View className="flex-row gap-2">
        <Button
          compact
          label="Ask"
          tone={props.tool.rule === ToolAsk ? "primary" : "secondary"}
          onPress={() => props.onChange(ToolAsk)}
        />
        <Button
          compact
          label="Allow"
          tone={props.tool.rule === ToolAllow ? "primary" : "secondary"}
          onPress={() => props.onChange(ToolAllow)}
        />
        <Button
          compact
          label="Block"
          tone={props.tool.rule === ToolBlock ? "primary" : "secondary"}
          onPress={() => props.onChange(ToolBlock)}
        />
      </View>
    </View>
  );
}

function AddConnection() {
  const connection = useConnection();
  const navigation = useNavigation();
  const action = useSettingsAction();
  const [url, setUrl] = useState("");
  const [check, setCheck] = useState<{ title: string; domain: string; authKind: string } | null>(
    null,
  );
  const [signInId, setSignInId] = useState("");
  useOAuthCompletion(signInId, async () => navigation.goBack());
  async function inspect() {
    await action.run(
      async () => setCheck(await checkServer(connection, url.trim())),
      "Couldn't reach that MCP server.",
    );
  }
  async function connect(nextUrl = url) {
    await action.run(async () => {
      const response = await addConnection(
        connection,
        nextUrl.trim(),
        ExpoLinking.createURL("settings"),
      );
      if (response.authorizeUrl) await Linking.openURL(response.authorizeUrl);
      if (response.signInId) setSignInId(response.signInId);
      else navigation.goBack();
    }, "Couldn't connect that server.");
  }
  return (
    <ScrollView
      contentContainerClassName="gap-6 px-4 pt-6 pb-10"
      keyboardShouldPersistTaps="handled"
    >
      <ErrorLine message={action.error} />
      <ListSection title="MCP server">
        <EntryField
          label="Server URL"
          value={url}
          onChange={setUrl}
          placeholder="https://example.com/mcp"
        />
      </ListSection>
      {check ? (
        <ListSection title="Server">
          <ListRow
            label={check.title}
            description={check.domain}
            value={check.authKind === "oauth" ? "Sign in" : "Ready"}
          />
        </ListSection>
      ) : null}
      <Button
        label={check ? "Connect" : "Continue"}
        busy={action.busy}
        onPress={() => void (check ? connect() : inspect())}
        fullWidth
      />
      {suggestsComposio(action.error) ? (
        <Button label="Use Composio" onPress={() => void connect(composioUrl)} fullWidth />
      ) : null}
    </ScrollView>
  );
}

function HarnessDetail(props: { id: string }) {
  const connection = useConnection();
  const action = useSettingsAction();
  const setup = useSettingsRequest(() => getSetup(connection), null);
  const usage = useSettingsRequest(() => getUsage(connection, false), null);
  const cli = useSettingsRequest(() => getCLIStatus(connection, props.id), null);
  const [label, setLabel] = useState("");
  const [key, setKey] = useState("");
  const kiro = props.id === "kiro";
  if (kiro && (setup.value === null || usage.value === null))
    return (
      <DetailsLoading
        label="Reading Kiro"
        loading={setup.loading || usage.loading}
        error={setup.error || usage.error}
      />
    );
  if (!kiro && cli.value === null)
    return <DetailsLoading label="Reading harness" loading={cli.loading} error={cli.error} />;
  async function addAccount() {
    await action.run(async () => {
      await addAgentAccount(connection, label.trim(), key);
      setLabel("");
      setKey("");
      await usage.refresh();
    }, "Couldn't add this Kiro account.");
  }
  if (!kiro && cli.value)
    return (
      <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
        <ErrorLine message={action.error} />
        <ListSection title="Status">
          <ListRow label="Installed" value={cli.value.installed ? "Yes" : "No"} />
          <ListRow
            label="Signed in"
            value={cli.value.signedIn ? cli.value.account || "Yes" : "No"}
          />
          <ListRow label="Plan" value={cli.value.plan} />
        </ListSection>
        <ListSection title="Limits">
          {cli.value.limits.map((limit) => (
            <ListRow key={limit.kind} label={limit.name} description={limitLine(limit)} />
          ))}
        </ListSection>
        <Button
          label="Check again"
          busy={cli.loading}
          onPress={() => void cli.refresh()}
          fullWidth
        />
      </ScrollView>
    );
  return (
    <ScrollView
      contentContainerClassName="gap-6 px-4 pt-6 pb-10"
      keyboardShouldPersistTaps="handled"
    >
      <ErrorLine message={action.error} />
      <ListSection title="Setup">
        <ListRow
          label="Kiro"
          value={
            setup.value?.agent.signedIn ? setup.value.agent.account || "Signed in" : "Not signed in"
          }
        />
        <ListRow
          label="Credits"
          value={
            usage.value?.available
              ? `${usage.value.plan} · ${usage.value.percent}% used`
              : usage.value?.problem
          }
        />
      </ListSection>
      <ListSection title="Accounts">
        {usage.value?.accounts.map((account) => (
          <ListRow
            key={account.id}
            label={account.label}
            description={[account.email, account.plan, account.status].filter(Boolean).join(" · ")}
            onPress={() =>
              confirm({
                title: `Remove ${account.label}?`,
                message: "Bots will stop using this account.",
                confirmText: "Remove",
                destructive: true,
                onConfirm: () =>
                  void action.run(async () => {
                    await removeAgentAccount(connection, account.id);
                    await usage.refresh();
                  }, "Couldn't remove this account."),
              })
            }
          />
        ))}
      </ListSection>
      <ListSection title="Add account">
        <EntryField label="Label" value={label} onChange={setLabel} placeholder="Personal" />
        <EntryField label="Key" value={key} onChange={setKey} secret />
      </ListSection>
      <Button label="Add account" busy={action.busy} onPress={() => void addAccount()} fullWidth />
      <Button label="Check again" onPress={() => void usage.refresh()} fullWidth />
    </ScrollView>
  );
}

function DetailBody(props: { section: PhoneSettingsSection; id: string }) {
  if (props.section === "computers") {
    if (props.id === "new") return <NewComputer id={props.id} />;
    if (props.id === "standalone") return <StandaloneSetup />;
    if (props.id.startsWith("machine:")) return <MachineDetail id={props.id.slice(8)} />;
    return <ComputerDetail id={props.id.slice(9)} />;
  }
  if (props.section === "members") return <MemberDetail id={props.id} />;
  if (props.section === "vault") return <SecretDetail id={props.id} />;
  if (props.section === "connections")
    return props.id === "new" ? <AddConnection /> : <ConnectionDetail id={props.id} />;
  return <HarnessDetail id={props.id} />;
}

function DetailGate(props: { section: PhoneSettingsSection; id: string }) {
  const connection = useConnection();
  const me = useSettingsRequest(() => getMe(connection), null);
  if (me.value === null) {
    return <DetailsLoading label="Reading settings" loading={me.loading} error={me.error} />;
  }
  const owner = isOwner(me.value.role);
  const unavailable =
    shownPhoneSettingsSection(props.section, owner, me.value.hosting) !== props.section ||
    (props.section === "computers" && props.id === "new" && !owner) ||
    (props.section === "computers" &&
      props.id === "standalone" &&
      !me.value.hosting.standaloneComputers);
  if (unavailable) {
    return (
      <EmptyState
        title="Settings unavailable"
        detail="This setting is not available to your account."
      />
    );
  }
  return <DetailBody section={props.section} id={props.id} />;
}

export function WorkspaceSettingDetailScreen() {
  const navigation = useNavigation();
  const { params } = useRoute<RouteProp<Routes, "WorkspaceSettingDetail">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title={params.title} onBack={() => navigation.goBack()}>
        <DetailGate section={params.section} id={params.id} />
      </ScreenFrame>
    </ServerProvider>
  );
}
