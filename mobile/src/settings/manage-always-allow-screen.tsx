import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { Search, X } from "lucide-react-native";
import { useCallback, useEffect, useRef, useState } from "react";
import { Pressable, ScrollView, TextInput, View } from "react-native";

import type { Bot, Vault } from "~/api/types";

import { describeError } from "@/api/connection";
import { getVault, setAlwaysAllowSecrets } from "@/api/endpoints";
import {
  alwaysAllowedBotIds,
  botName,
  filterEligibleBots,
  sameBotSelection,
} from "@/settings/always-allow";
import { useLive } from "@/live/use-live";
import type { Routes } from "@/navigation/routes";
import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { confirm } from "@/ui/dialog";
import { ErrorLine } from "@/ui/error-line";
import { ScreenFrame } from "@/ui/screen-frame";
import { useTokenColor } from "@/ui/use-token-color";
import { ServerProvider, useConnection } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes>;

function Status(props: { children: string }) {
  return (
    <AppText accessibilityLiveRegion="polite" className="px-4 py-3 text-sm text-muted-foreground">
      {props.children}
    </AppText>
  );
}

function selectedBotNames(selected: string[], bots: Bot[]): string[] {
  return selected.map((botId) => botName(botId, bots));
}

function BotRow(props: {
  botId: string;
  bots: Bot[];
  selected: boolean;
  disabled: boolean;
  onPress: () => void;
}) {
  const ripple = useTokenColor("bg-accent");
  const name = botName(props.botId, props.bots);
  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityLabel={name}
      accessibilityState={{ checked: props.selected, disabled: props.disabled }}
      disabled={props.disabled}
      onPress={props.onPress}
      android_ripple={{ color: ripple }}
      className={cn(
        "min-h-14 flex-row items-center justify-between gap-4 px-4 py-3",
        props.disabled && "opacity-50",
      )}
    >
      <AppText className="min-w-0 flex-1 text-heading text-foreground">{name}</AppText>
      <AppText className="text-sm text-muted-foreground">
        {props.selected ? "Selected" : "Not selected"}
      </AppText>
    </Pressable>
  );
}

function SearchField(props: {
  query: string;
  disabled: boolean;
  onQueryChange: (query: string) => void;
}) {
  const [focused, setFocused] = useState(false);
  const input = useTokenColor("text-foreground");
  const muted = useTokenColor("text-muted-foreground");
  return (
    <View className="gap-1 px-4 py-3">
      <AppText accessible={false} className="text-sm text-muted-foreground">
        Search eligible bots
      </AppText>
      <View
        className={cn(
          "min-h-12 flex-row items-center rounded-xl bg-card pl-3",
          props.disabled
            ? "border border-muted-foreground bg-muted"
            : focused
              ? "border-2 border-primary"
              : "border border-muted-foreground",
        )}
      >
        <Search
          accessible={false}
          accessibilityElementsHidden
          color={muted}
          importantForAccessibility="no"
          size={20}
        />
        <TextInput
          accessibilityLabel="Search eligible bots"
          accessibilityState={{ disabled: props.disabled }}
          autoCapitalize="none"
          autoCorrect={false}
          autoFocus
          editable={!props.disabled}
          onBlur={() => setFocused(false)}
          onChangeText={props.onQueryChange}
          onFocus={() => setFocused(true)}
          placeholder="Type a bot name"
          placeholderTextColor={muted}
          returnKeyType="search"
          value={props.query}
          className="min-h-12 flex-1 py-1 pl-2 font-sans text-heading text-foreground"
          style={{ color: input }}
        />
        {props.query !== "" ? (
          <Pressable
            accessibilityLabel="Clear bot search"
            accessibilityRole="button"
            accessibilityState={{ disabled: props.disabled }}
            disabled={props.disabled}
            onPress={() => props.onQueryChange("")}
            className={cn(
              "size-12 items-center justify-center active:opacity-70",
              props.disabled && "opacity-50",
            )}
          >
            <X color={muted} size={20} />
          </Pressable>
        ) : null}
      </View>
    </View>
  );
}

export function ManageAlwaysAllowPicker() {
  const connection = useConnection();
  const bots = useLive((live) => live.bots);
  const vaultVersion = useLive((live) => live.vaultVersion);
  const [vault, setVault] = useState<Vault | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [saveError, setSaveError] = useState("");
  const [draft, setDraft] = useState<string[] | null>(null);
  const [saving, setSaving] = useState(false);
  const [query, setQuery] = useState("");
  const requestVersion = useRef(0);
  const reviewVersion = useRef(0);
  const seenVaultVersion = useRef(vaultVersion);
  const savingRef = useRef(false);

  const load = useCallback(async () => {
    requestVersion.current += 1;
    const request = requestVersion.current;
    setLoading(true);
    setLoadError("");
    try {
      const loaded = await getVault(connection);
      if (request !== requestVersion.current) return null;
      setVault(loaded);
      reviewVersion.current += 1;
      return loaded;
    } catch (failure) {
      if (request === requestVersion.current)
        setLoadError(describeError(failure, "Couldn't load secret access."));
      return null;
    } finally {
      if (request === requestVersion.current) setLoading(false);
    }
  }, [connection]);

  useEffect(() => {
    let active = true;
    void Promise.resolve().then(() => {
      if (active) return load();
      return undefined;
    });
    return () => {
      active = false;
      requestVersion.current += 1;
      reviewVersion.current += 1;
    };
  }, [load]);

  useEffect(() => {
    if (seenVaultVersion.current === vaultVersion) return;
    seenVaultVersion.current = vaultVersion;
    reviewVersion.current += 1;
    setDraft(null);
    setSaveError("");
    void load();
  }, [load, vaultVersion]);

  const selected = draft ?? alwaysAllowedBotIds(vault?.bots ?? []);
  const visible = vault === null ? [] : filterEligibleBots(vault.bots, bots, query);
  const selectedVisible = visible.filter((botId) => selected.includes(botId));
  const matchingVisible = visible.filter((botId) => !selected.includes(botId));
  const changed = !sameBotSelection(selected, alwaysAllowedBotIds(vault?.bots ?? []));
  const disabled = loading || saving || vault === null;
  const noMatch = vault !== null && query.trim() !== "" && visible.length === 0;

  function changeSelection(botId: string) {
    reviewVersion.current += 1;
    setSaveError("");
    setDraft((current) => {
      const selection = current ?? alwaysAllowedBotIds(vault?.bots ?? []);
      return selection.includes(botId)
        ? selection.filter((knownId) => knownId !== botId)
        : [...selection, botId];
    });
  }

  async function saveSelection(next: string[], expected: string[]) {
    if (savingRef.current) return;
    savingRef.current = true;
    setSaving(true);
    setSaveError("");
    requestVersion.current += 1;
    try {
      const current = await getVault(connection);
      const currentSelection = alwaysAllowedBotIds(current.bots);
      if (!sameBotSelection(currentSelection, expected)) {
        setVault(current);
        setDraft(null);
        setSaveError("Secret access changed. Review the current selection before saving.");
        return;
      }
      const changes = current.bots.filter(
        (access) => access.alwaysAllow !== next.includes(access.botId),
      );
      await Promise.all(
        changes.map((access) =>
          setAlwaysAllowSecrets(connection, access.botId, next.includes(access.botId)),
        ),
      );
      const updated = await getVault(connection);
      setVault(updated);
      setDraft(null);
      if (!sameBotSelection(alwaysAllowedBotIds(updated.bots), next))
        setSaveError(
          "Secret access changed while saving. Review the current selection before saving.",
        );
    } catch (failure) {
      setDraft(null);
      setSaveError(
        describeError(failure, "Couldn't save secret access. Reload to see the current selection."),
      );
      void load();
    } finally {
      savingRef.current = false;
      setSaving(false);
    }
  }

  function reviewChanges() {
    if (vault === null) return;
    const selection = [...selected];
    const expected = alwaysAllowedBotIds(vault.bots);
    const generation = reviewVersion.current;
    const names = selectedBotNames(selection, bots);
    const message =
      names.length === 0
        ? "No bots will be able to use your secrets without asking."
        : `${names.join(", ")} can use all current and future secrets you own through use_secret and sign_in without asking. Turns started externally still require your approval.`;
    confirm({
      title: "Review always allow?",
      message,
      confirmText: "Save access",
      destructive: names.length === 0,
      onConfirm: () => {
        if (generation !== reviewVersion.current) return;
        void saveSelection(selection, expected);
      },
    });
  }

  return (
    <ScrollView contentContainerClassName="gap-2 pb-10" keyboardShouldPersistTaps="handled">
      <SearchField query={query} disabled={disabled} onQueryChange={setQuery} />
      {loading ? <Status>Loading eligible bots.</Status> : null}
      {loadError ? (
        <View className="gap-2 px-4 py-3">
          <ErrorLine message={loadError} />
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Retry loading eligible bots"
            onPress={() => void load()}
            className="min-h-12 justify-center self-start py-2"
          >
            <AppText className="text-heading text-primary">Retry</AppText>
          </Pressable>
        </View>
      ) : null}
      {saveError ? (
        <View className="gap-2 px-4 py-3">
          <ErrorLine message={saveError} />
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Reload secret access"
            onPress={() => void load()}
            className="min-h-12 justify-center self-start py-2"
          >
            <AppText className="text-heading text-primary">Reload</AppText>
          </Pressable>
        </View>
      ) : null}
      {vault !== null && vault.bots.length === 0 && !loading ? (
        <Status>No eligible bots can use your secrets.</Status>
      ) : null}
      {selectedVisible.length > 0 ? (
        <>
          <AppText
            accessibilityRole="header"
            className="px-4 pt-4 pb-2 text-label text-muted-foreground"
          >
            Selected bots
          </AppText>
          {selectedVisible.map((botId) => (
            <BotRow
              key={botId}
              botId={botId}
              bots={bots}
              selected
              disabled={disabled}
              onPress={() => changeSelection(botId)}
            />
          ))}
        </>
      ) : null}
      {matchingVisible.length > 0 ? (
        <>
          <AppText
            accessibilityRole="header"
            className="px-4 pt-4 pb-2 text-label text-muted-foreground"
          >
            {query.trim() === "" ? "Eligible bots" : "Search results"}
          </AppText>
          {matchingVisible.map((botId) => (
            <BotRow
              key={botId}
              botId={botId}
              bots={bots}
              selected={false}
              disabled={disabled}
              onPress={() => changeSelection(botId)}
            />
          ))}
        </>
      ) : null}
      {noMatch ? <Status>No eligible bots match.</Status> : null}
      {saving ? <Status>Saving secret access.</Status> : null}
      {changed && !saving ? (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Review always allow changes"
          onPress={reviewChanges}
          className="min-h-12 justify-center self-center px-4 py-2"
        >
          <AppText className="text-heading text-primary">Review changes</AppText>
        </Pressable>
      ) : null}
    </ScrollView>
  );
}

export function ManageAlwaysAllowScreen() {
  const navigation = useNavigation<Navigation>();
  const { params } = useRoute<RouteProp<Routes, "ManageAlwaysAllow">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title="Always allow" onBack={() => navigation.goBack()}>
        <ManageAlwaysAllowPicker />
      </ScreenFrame>
    </ServerProvider>
  );
}
