import { useEffect, useState } from "react";

import type { Bot } from "~/api/types";
import { Button } from "~/components/ui/button";
import { BotField } from "~/features/bots/bot-field";
import { describeError, updateBot } from "~/api/client";
import { useMembersStore } from "~/state/members-store";
import { upsertBot } from "~/state/bots-store";
import { useMyId } from "~/state/me-store";

export function BotSharingField({ bot }: { bot: Bot }) {
  const myId = useMyId();
  const members = useMembersStore((state) => state.members).filter((member) => member.id !== myId);
  const [selected, setSelected] = useState<string[]>(bot.sharedWith ?? []);
  const [everyone, setEveryone] = useState(bot.sharedWithAll);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    setSelected(bot.sharedWith ?? []);
    setEveryone(bot.sharedWithAll);
  }, [bot.sharedWith, bot.sharedWithAll]);

  if (bot.ownerId !== myId) return null;
  const unavailable = bot.computer === "pc";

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

  function toggle(memberId: string, checked: boolean) {
    setSelected((current) =>
      checked ? [...current, memberId] : current.filter((id) => id !== memberId),
    );
  }

  return (
    <BotField label="Share with">
      <div className="flex flex-col gap-2 rounded-md border border-border px-3 py-2.5 text-sm">
        <label className="flex items-center gap-2">
          <input
            type="checkbox"
            checked={everyone}
            disabled={unavailable}
            onChange={(event) => setEveryone(event.target.checked)}
          />
          Everyone in this workspace
        </label>
        {members.map((member) => (
          <label key={member.id} className="flex items-center gap-2">
            <input
              type="checkbox"
              checked={selected.includes(member.id)}
              disabled={unavailable || everyone}
              onChange={(event) => toggle(member.id, event.target.checked)}
            />
            {member.name || "Someone"}
          </label>
        ))}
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
