import { Dialog } from "@base-ui/react/dialog";
import { useState } from "react";

import { describeError } from "~/api/client";
import type { Bot } from "~/api/types";
import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogTitle } from "~/components/ui/dialog-title";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { saveBot } from "~/features/bots/bot-updates";
import { closeRenameBotDialog } from "~/state/bot-dialogs-store";

export function RenameBotForm({ bot }: { bot: Bot }) {
  const [name, setName] = useState(bot.name);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const trimmed = name.trim();

  async function rename() {
    setSaving(true);
    setError(null);
    try {
      await saveBot(bot.id, { name: trimmed });
      closeRenameBotDialog();
    } catch (cause) {
      setError(describeError(cause, "Could not rename the bot."));
    } finally {
      setSaving(false);
    }
  }

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        if (trimmed.length > 0 && !saving) void rename();
      }}
    >
      <DialogHeader>
        <DialogTitle>Rename bot</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <InputGroup>
          <InputGroupInput
            autoFocus
            aria-label="Name"
            maxLength={60}
            value={name}
            onChange={(event) => setName(event.currentTarget.value)}
          />
        </InputGroup>
        {error ? (
          <p role="alert" className="text-xs text-destructive-foreground">
            {error}
          </p>
        ) : null}
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        <Button type="submit" disabled={trimmed.length === 0 || saving}>
          Save
        </Button>
      </DialogFooter>
    </form>
  );
}
