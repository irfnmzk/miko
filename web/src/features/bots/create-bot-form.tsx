import { Dialog } from "@base-ui/react/dialog";
import { Dice5Icon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { DialogDescription } from "~/components/ui/dialog-description";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogTitle } from "~/components/ui/dialog-title";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Spinner } from "~/components/ui/spinner";
import { BotField } from "~/features/bots/bot-field";
import { MascotArt } from "~/features/bots/mascot-art";
import { useCreateBot } from "~/features/bots/use-create-bot";
import { ProviderModelPicker } from "~/features/composer/provider-model-picker";

export function CreateBotForm() {
  const form = useCreateBot();

  return (
    <form onSubmit={form.submit} className="flex min-h-0 flex-col">
      <DialogHeader>
        <DialogTitle>New bot</DialogTitle>
        <DialogDescription>
          It says hello and asks what job to do. You set the job in the chat.
        </DialogDescription>
      </DialogHeader>
      <DialogPanel>
        <div className="flex flex-col items-center gap-2 pb-1">
          <MascotArt mascot={form.mascot} className="size-20" />
          <Button type="button" size="xs" variant="ghost-muted" onClick={form.reroll}>
            <Dice5Icon />
            Reroll
          </Button>
        </div>
        <BotField label="Name">
          <InputGroup>
            <InputGroupInput
              autoFocus
              aria-label="Name"
              placeholder="Scout"
              maxLength={60}
              value={form.name}
              onChange={(event) => form.setName(event.currentTarget.value)}
            />
          </InputGroup>
        </BotField>
        <BotField label="Model">
          <div className="-ms-2 flex">
            <ProviderModelPicker picker={form.picker} />
          </div>
        </BotField>
        {form.error ? (
          <p role="alert" className="text-xs text-destructive-foreground">
            {form.error}
          </p>
        ) : null}
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        <Button type="submit" disabled={!form.canCreate}>
          {form.creating ? <Spinner size="sm" /> : null}
          Create
        </Button>
      </DialogFooter>
    </form>
  );
}
