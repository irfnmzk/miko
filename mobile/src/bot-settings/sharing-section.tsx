import { useState } from "react";
import { Pressable, TextInput, View } from "react-native";

import type { Bot, Member } from "~/api/types";

import { displayedMemberName, filterMembers } from "@/bot-settings/member-filter";
import { useBotSharing } from "@/bot-settings/use-bot-sharing";
import { confirm } from "@/ui/dialog";
import { ErrorLine } from "@/ui/error-line";
import { AppText } from "@/ui/app-text";
import { ListSection } from "@/ui/list-section";
import { SwitchRow } from "@/ui/switch-row";
import { useTokenColor } from "@/ui/use-token-color";

function RecipientRow(props: {
  member: Member;
  selected: boolean;
  disabled: boolean;
  onPress: () => void;
}) {
  const ripple = useTokenColor("bg-accent");
  const name = displayedMemberName(props.member);
  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityLabel={name}
      accessibilityState={{ checked: props.selected, disabled: props.disabled }}
      disabled={props.disabled}
      onPress={props.onPress}
      android_ripple={{ color: ripple }}
      className="min-h-14 justify-center px-4 py-3"
    >
      <AppText className="text-heading text-foreground">{name}</AppText>
    </Pressable>
  );
}

function Status(props: { children: string }) {
  return (
    <AppText accessibilityLiveRegion="polite" className="px-4 py-3 text-sm text-muted-foreground">
      {props.children}
    </AppText>
  );
}

export function SharingSection(props: { bot: Bot; myId: string }) {
  const sharing = useBotSharing(props.bot, props.myId, true);
  const [query, setQuery] = useState("");
  const inputColor = useTokenColor("text-foreground");
  const placeholder = useTokenColor("text-muted-foreground");
  if (!sharing.shown) return null;
  const members = filterMembers(sharing.members, query);
  const shared = new Set(sharing.sharedWith);
  const changesUnavailable = sharing.unavailable || sharing.everyone || sharing.saving;

  function confirmMember(member: Member) {
    const name = displayedMemberName(member);
    const selected = shared.has(member.id);
    const next = {
      shareWith: selected
        ? sharing.sharedWith.filter((memberId) => memberId !== member.id)
        : [...sharing.sharedWith, member.id],
      shareWithAll: sharing.everyone,
    };
    confirm({
      title: selected ? `Stop sharing with ${name}?` : `Share with ${name}?`,
      message: selected
        ? `${props.bot.name} will no longer be shared with ${name}.`
        : `${props.bot.name} will be shared with ${name}.`,
      confirmText: selected ? "Stop sharing" : "Share",
      destructive: selected,
      onConfirm: () => sharing.change(next),
    });
  }

  return (
    <ListSection
      title="Share with"
      footer={sharing.unavailable ? "PC bots cannot be shared." : undefined}
    >
      <SwitchRow
        label="Everyone in this workspace"
        on={sharing.everyone}
        disabled={sharing.unavailable || sharing.saving}
        onChange={sharing.setEveryone}
      />
      {sharing.everyone ? (
        <Status>
          Everyone in this workspace has access. Turn this off to change individual recipients.
        </Status>
      ) : null}
      <View className="min-h-20 justify-center gap-1 px-4 py-3">
        <AppText className="text-sm text-muted-foreground">Search workspace members</AppText>
        <TextInput
          accessibilityLabel="Search workspace members"
          editable={!sharing.unavailable}
          value={query}
          onChangeText={setQuery}
          placeholder="Search members"
          placeholderTextColor={placeholder}
          autoCapitalize="none"
          autoCorrect={false}
          returnKeyType="search"
          className="min-h-12 py-1 font-sans text-heading text-foreground"
          style={{ color: inputColor }}
        />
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
      {!sharing.loading && sharing.membersError === "" && members.length === 0 ? (
        <Status>No workspace members match.</Status>
      ) : null}
      {!sharing.loading && sharing.membersError === ""
        ? members.map((member) => (
            <RecipientRow
              key={member.id}
              member={member}
              selected={shared.has(member.id)}
              disabled={changesUnavailable}
              onPress={() => confirmMember(member)}
            />
          ))
        : null}
      {sharing.saving ? <Status>Saving sharing changes.</Status> : null}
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
    </ListSection>
  );
}
