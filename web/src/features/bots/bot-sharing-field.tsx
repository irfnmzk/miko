import { PlusIcon, SearchIcon, XIcon } from "lucide-react";
import { useState } from "react";

import { describeError, updateBot } from "~/api/client";
import type { Bot } from "~/api/types";
import { Button } from "~/components/ui/button";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Switch } from "~/components/ui/switch";
import { BotField } from "~/features/bots/bot-field";
import { PersonAvatar } from "~/features/members/person-avatar";
import { upsertBot } from "~/state/bots-store";
import { useMembersStore } from "~/state/members-store";
import { useMyId } from "~/state/me-store";

export function BotSharingField({ bot }: { bot: Bot }) {
  const myId = useMyId();
  if (bot.ownerId !== myId) return null;

  const key = `${bot.id}:${bot.sharedWithAll}:${bot.sharedWith?.join(",") ?? ""}`;
  return <BotSharingEditor key={key} bot={bot} myId={myId} />;
}

function BotSharingEditor({ bot, myId }: { bot: Bot; myId: string }) {
  const members = useMembersStore((state) => state.members).filter((member) => member.id !== myId);
  const [selected, setSelected] = useState<string[]>(bot.sharedWith ?? []);
  const [everyone, setEveryone] = useState(bot.sharedWithAll);
  const [query, setQuery] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const unavailable = bot.computer === "pc";
  const selectionDisabled = unavailable || everyone;
  const selectedMembers = members.filter((member) => selected.includes(member.id));
  const normalizedQuery = query.trim().toLowerCase();
  const matchingMembers =
    normalizedQuery === ""
      ? []
      : members.filter(
          (member) =>
            !selected.includes(member.id) &&
            (member.name || "Someone").toLowerCase().includes(normalizedQuery),
        );

  async function save() {
    setSaving(true);
    setError("");
    try {
      const updated = await updateBot(bot.id, { shareWith: selected, shareWithAll: everyone });
      upsertBot(updated);
    } catch (cause) {
      setError(describeError(cause, "Could not update sharing."));
    } finally {
      setSaving(false);
    }
  }

  function add(memberId: string) {
    setSelected((current) => (current.includes(memberId) ? current : [...current, memberId]));
    setQuery("");
  }

  function remove(memberId: string) {
    setSelected((current) => current.filter((id) => id !== memberId));
  }

  return (
    <BotField label="Share with">
      <div className="flex flex-col gap-3 rounded-md border border-border px-3 py-2.5 text-sm">
        <label className="flex cursor-pointer items-center justify-between gap-3">
          <span className="text-sm">Everyone in this workspace</span>
          <Switch checked={everyone} disabled={unavailable} onCheckedChange={setEveryone} />
        </label>
        <div className="flex flex-col gap-2">
          <InputGroup>
            <SearchIcon aria-hidden className="ms-2.5 size-4 shrink-0 text-muted-foreground" />
            <InputGroupInput
              type="search"
              aria-label="Search workspace members"
              placeholder="Search members"
              value={query}
              disabled={selectionDisabled}
              onChange={(event) => setQuery(event.currentTarget.value)}
            />
          </InputGroup>
          {normalizedQuery !== "" && !selectionDisabled ? (
            matchingMembers.length > 0 ? (
              <ul
                aria-label="Matching workspace members"
                className="overflow-hidden rounded-md border border-border"
              >
                {matchingMembers.map((member) => {
                  const name = member.name || "Someone";
                  return (
                    <li key={member.id}>
                      <button
                        type="button"
                        className="flex w-full items-center gap-2 px-2.5 py-2 text-left outline-none hover:bg-accent focus-visible:bg-accent"
                        onClick={() => add(member.id)}
                      >
                        <PersonAvatar name={name} className="size-5 text-2xs" />
                        <span className="min-w-0 flex-1 truncate">{name}</span>
                        <PlusIcon aria-hidden className="size-4 shrink-0 text-muted-foreground" />
                      </button>
                    </li>
                  );
                })}
              </ul>
            ) : (
              <p className="text-xs text-muted-foreground">No members match.</p>
            )
          ) : null}
        </div>
        {selectedMembers.length > 0 ? (
          <div className="flex flex-wrap gap-1.5" aria-label="Selected workspace members">
            {selectedMembers.map((member) => {
              const name = member.name || "Someone";
              return (
                <Button
                  key={member.id}
                  type="button"
                  size="xs-pill"
                  variant="outline"
                  disabled={selectionDisabled}
                  aria-label={`Remove ${name}`}
                  onClick={() => remove(member.id)}
                >
                  <PersonAvatar name={name} className="size-4 text-2xs" />
                  <span className="max-w-36 truncate">{name}</span>
                  <XIcon aria-hidden />
                </Button>
              );
            })}
          </div>
        ) : null}
        <Button
          type="button"
          size="sm"
          variant="outline"
          disabled={unavailable || saving}
          onClick={() => void save()}
        >
          {saving ? "Saving…" : "Save sharing"}
        </Button>
        {unavailable ? (
          <p className="text-xs text-muted-foreground">PC bots cannot be shared.</p>
        ) : null}
        {error ? (
          <p role="alert" className="text-xs text-destructive-foreground">
            {error}
          </p>
        ) : null}
      </div>
    </BotField>
  );
}
