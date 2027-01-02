import { LegendList } from "@legendapp/list/react-native";
import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { Search, X } from "lucide-react-native";
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { Pressable, TextInput, View } from "react-native";

import type { Bot, Member } from "~/api/types";

import { displayedMemberName, filterMembers } from "@/bot-settings/member-filter";
import { type BotSharing, useBotSharing } from "@/bot-settings/use-bot-sharing";
import type { Routes } from "@/navigation/routes";
import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { confirm } from "@/ui/dialog";
import { ErrorLine } from "@/ui/error-line";
import { ScreenFrame } from "@/ui/screen-frame";
import { SwitchRow } from "@/ui/switch-row";
import { useTokenColor } from "@/ui/use-token-color";
import { useBotSettings } from "@/bot-settings/use-bot-settings";
import { ServerProvider } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes>;
type PickerItem =
  | { key: string; type: "heading"; title: string }
  | { key: string; type: "member"; member: Member };

function sameRecipients(first: string[], second: string[]): boolean {
  return first.length === second.length && first.every((memberId) => second.includes(memberId));
}

interface SharingConfirmation {
  current: {
    generation: number;
    sharing: BotSharing;
  };
}

function sharingChanged(first: BotSharing, second: BotSharing): boolean {
  return (
    first.everyone !== second.everyone ||
    !sameRecipients(first.sharedWith, second.sharedWith) ||
    first.saving !== second.saving ||
    first.sharingError !== second.sharingError ||
    first.unavailable !== second.unavailable
  );
}

function useSharingConfirmation(sharing: BotSharing): SharingConfirmation {
  const confirmation = useRef({ generation: 0, sharing });
  useLayoutEffect(() => {
    if (sharingChanged(confirmation.current.sharing, sharing)) {
      confirmation.current.generation += 1;
    }
    confirmation.current.sharing = sharing;
  });
  useEffect(
    () => () => {
      confirmation.current.generation += 1;
    },
    [],
  );
  return confirmation;
}

function confirmationIsCurrent(confirmation: SharingConfirmation, generation: number): boolean {
  const sharing = confirmation.current.sharing;
  return (
    confirmation.current.generation === generation &&
    !sharing.unavailable &&
    !sharing.saving &&
    sharing.sharingError === ""
  );
}

function recipientItems(members: Member[], selected: string[], query: string): PickerItem[] {
  const selectedIds = new Set(selected);
  const selectedMembers = members.filter((member) => selectedIds.has(member.id));
  const matches = query.trim() === "" ? [] : filterMembers(members, query);
  const unselectedMatches = matches.filter((member) => !selectedIds.has(member.id));
  return [
    ...(selectedMembers.length === 0
      ? []
      : [
          { key: "selected-heading", type: "heading" as const, title: "Selected people" },
          ...selectedMembers.map((member) => ({ key: member.id, type: "member" as const, member })),
        ]),
    ...(unselectedMatches.length === 0
      ? []
      : [
          { key: "results-heading", type: "heading" as const, title: "Search results" },
          ...unselectedMatches.map((member) => ({
            key: `result-${member.id}`,
            type: "member" as const,
            member,
          })),
        ]),
  ];
}

function Status(props: { children: string }) {
  return (
    <AppText accessibilityLiveRegion="polite" className="px-4 py-3 text-sm text-muted-foreground">
      {props.children}
    </AppText>
  );
}

function RecipientRow(props: {
  member: Member;
  selected: boolean;
  disabled: boolean;
  onPress: () => void;
}) {
  const ripple = useTokenColor("bg-accent");
  const name = displayedMemberName(props.member);
  const state = props.selected ? "Selected" : "Not selected";
  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityLabel={name}
      accessibilityState={{ checked: props.selected, disabled: props.disabled }}
      disabled={props.disabled}
      onPress={props.onPress}
      android_ripple={{ color: ripple }}
      className="min-h-14 flex-row items-center justify-between gap-4 px-4 py-3"
    >
      <AppText className="min-w-0 flex-1 text-heading text-foreground">{name}</AppText>
      <AppText className="text-sm text-muted-foreground">{state}</AppText>
    </Pressable>
  );
}

function PickerHeader(props: {
  query: string;
  onQueryChange: (query: string) => void;
  sharing: BotSharing;
  selectedCount: number;
  onEveryoneChange: (everyone: boolean) => void;
}) {
  const [focused, setFocused] = useState(false);
  const inputColor = useTokenColor("text-foreground");
  const muted = useTokenColor("text-muted-foreground");
  const { sharing } = props;
  const disabled = sharing.unavailable;
  const noMatch =
    !sharing.loading &&
    sharing.membersError === "" &&
    props.query.trim() !== "" &&
    filterMembers(sharing.members, props.query).length === 0;
  return (
    <>
      <SwitchRow
        label="Everyone in this workspace"
        description="Give every current workspace member access."
        on={sharing.everyone}
        disabled={sharing.unavailable || sharing.saving}
        onChange={props.onEveryoneChange}
      />
      {sharing.everyone ? (
        <Status>
          Everyone in this workspace has access. Named selections remain saved and take effect when
          this is turned off.
        </Status>
      ) : null}
      <View className="gap-1 px-4 py-3">
        <AppText accessible={false} className="text-sm text-muted-foreground">
          Search workspace members
        </AppText>
        <View
          className={cn(
            "min-h-12 flex-row items-center rounded-xl bg-card pl-3",
            disabled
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
            accessibilityLabel="Search workspace members"
            accessibilityState={{ disabled }}
            autoCapitalize="none"
            autoCorrect={false}
            autoFocus
            editable={!disabled}
            onBlur={() => setFocused(false)}
            onChangeText={props.onQueryChange}
            onFocus={() => setFocused(true)}
            placeholder="Type a name"
            placeholderTextColor={muted}
            returnKeyType="search"
            value={props.query}
            className="min-h-12 flex-1 py-1 pl-2 font-sans text-heading text-foreground"
            style={{ color: inputColor }}
          />
          {props.query !== "" ? (
            <Pressable
              accessibilityLabel="Clear member search"
              accessibilityRole="button"
              accessibilityState={{ disabled }}
              disabled={disabled}
              onPress={() => props.onQueryChange("")}
              className={cn(
                "size-12 items-center justify-center active:opacity-70",
                disabled && "opacity-50",
              )}
            >
              <X color={muted} size={20} />
            </Pressable>
          ) : null}
        </View>
      </View>
      {sharing.loading ? <Status>Loading workspace members.</Status> : null}
      {sharing.membersError ? (
        <View className="gap-2 px-4 py-3">
          <ErrorLine message={sharing.membersError} />
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Retry loading workspace members"
            onPress={sharing.retryMembers}
            className="min-h-12 justify-center self-start py-2"
          >
            <AppText className="text-heading text-primary">Retry</AppText>
          </Pressable>
        </View>
      ) : null}
      {!sharing.loading && sharing.membersError === "" && props.query.trim() === "" ? (
        <Status>
          {props.selectedCount === 0
            ? "Search for a workspace member to give access."
            : "Selected people have named access. Search to add more people."}
        </Status>
      ) : null}
      {noMatch ? <Status>No workspace members match.</Status> : null}
      {sharing.saving ? <Status>Saving access changes.</Status> : null}
      {sharing.sharingError ? (
        <View className="gap-2 px-4 py-3">
          <ErrorLine message={sharing.sharingError} />
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Retry sharing change"
            onPress={sharing.retrySharing}
            className="min-h-12 justify-center self-start py-2"
          >
            <AppText className="text-heading text-primary">Retry</AppText>
          </Pressable>
        </View>
      ) : null}
    </>
  );
}

export function ManageAccessPicker(props: { bot: Bot; sharing: BotSharing }) {
  const [query, setQuery] = useState("");
  const confirmation = useSharingConfirmation(props.sharing);
  return (
    <ManageAccessDraft
      key={props.sharing.everyone ? "everyone" : "named"}
      bot={props.bot}
      sharing={props.sharing}
      confirmation={confirmation}
      query={query}
      onQueryChange={setQuery}
    />
  );
}

function ManageAccessDraft(props: {
  bot: Bot;
  sharing: BotSharing;
  confirmation: SharingConfirmation;
  query: string;
  onQueryChange: (query: string) => void;
}) {
  const [draft, setDraft] = useState<string[] | null>(null);
  const [submitted, setSubmitted] = useState(false);
  const selected =
    props.sharing.everyone ||
    (submitted && !props.sharing.saving && props.sharing.sharingError !== "")
      ? props.sharing.sharedWith
      : (draft ?? props.sharing.sharedWith);
  const items = useMemo(
    () => recipientItems(props.sharing.members, selected, props.query),
    [props.sharing.members, props.query, selected],
  );
  const changed = !props.sharing.everyone && !sameRecipients(selected, props.sharing.sharedWith);
  const changesUnavailable =
    props.sharing.unavailable || props.sharing.everyone || props.sharing.saving;

  function toggleRecipient(memberId: string) {
    setSubmitted(false);
    setDraft((previous) => {
      const current =
        submitted && !props.sharing.saving && props.sharing.sharingError !== ""
          ? props.sharing.sharedWith
          : (previous ?? props.sharing.sharedWith);
      return current.includes(memberId)
        ? current.filter((knownId) => knownId !== memberId)
        : [...current, memberId];
    });
  }

  function confirmNamedChanges() {
    const names = props.sharing.members
      .filter((member) => selected.includes(member.id))
      .map(displayedMemberName);
    const generation = props.confirmation.current.generation;
    confirm({
      title: "Save named access?",
      message:
        names.length === 0
          ? `${props.bot.name} will no longer be shared with named people.`
          : `${props.bot.name} will be shared with ${names.join(", ")}.`,
      confirmText: "Save access",
      onConfirm: () => {
        if (!confirmationIsCurrent(props.confirmation, generation)) return;
        setSubmitted(true);
        props.confirmation.current.sharing.change({ shareWith: selected, shareWithAll: false });
      },
    });
  }

  function confirmEveryone(everyone: boolean) {
    const generation = props.confirmation.current.generation;
    confirm({
      title: everyone ? "Share with everyone in this workspace?" : "Stop sharing with everyone?",
      message: everyone
        ? `Every current workspace member will gain access to ${props.bot.name}.`
        : "Only named recipients will have access again.",
      confirmText: everyone ? "Share with everyone" : "Stop sharing",
      destructive: !everyone,
      onConfirm: () => {
        if (!confirmationIsCurrent(props.confirmation, generation)) return;
        if (everyone) {
          setDraft(null);
          setSubmitted(false);
        }
        props.confirmation.current.sharing.setEveryone(everyone);
      },
    });
  }

  return (
    <View className="flex-1">
      <LegendList
        data={items}
        keyExtractor={(item) => item.key}
        estimatedItemSize={56}
        keyboardDismissMode="on-drag"
        keyboardShouldPersistTaps="handled"
        ListHeaderComponent={
          <PickerHeader
            query={props.query}
            onQueryChange={props.onQueryChange}
            sharing={props.sharing}
            selectedCount={selected.length}
            onEveryoneChange={confirmEveryone}
          />
        }
        ListFooterComponent={
          changed ? (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Review named access changes"
              disabled={props.sharing.saving}
              onPress={confirmNamedChanges}
              className="min-h-12 justify-center self-center px-4 py-2"
            >
              <AppText className="text-heading text-primary">Review named access</AppText>
            </Pressable>
          ) : null
        }
        renderItem={({ item }) =>
          item.type === "heading" ? (
            <AppText
              accessibilityRole="header"
              className="px-4 pt-4 pb-2 text-label text-muted-foreground"
            >
              {item.title}
            </AppText>
          ) : (
            <RecipientRow
              member={item.member}
              selected={selected.includes(item.member.id)}
              disabled={changesUnavailable}
              onPress={() => toggleRecipient(item.member.id)}
            />
          )
        }
      />
    </View>
  );
}

function ManageAccessContent(props: { bot: Bot; myId: string }) {
  const sharing = useBotSharing(props.bot, props.myId, true);
  return <ManageAccessPicker bot={props.bot} sharing={sharing} />;
}

function ManageAccessBody(props: { botId: string }) {
  const settings = useBotSettings(props.botId);
  if (settings.bot === undefined || !settings.owner) return null;
  return <ManageAccessContent bot={settings.bot} myId={settings.myId} />;
}

export function ManageAccessScreen() {
  const navigation = useNavigation<Navigation>();
  const { params } = useRoute<RouteProp<Routes, "ManageBotAccess">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title="Manage access" onBack={() => navigation.goBack()}>
        <ManageAccessBody botId={params.botId} />
      </ScreenFrame>
    </ServerProvider>
  );
}
