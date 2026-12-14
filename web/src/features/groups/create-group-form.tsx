import { Dialog } from "@base-ui/react/dialog";

import { Button } from "~/components/ui/button";
import { DialogDescription } from "~/components/ui/dialog-description";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogTitle } from "~/components/ui/dialog-title";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Spinner } from "~/components/ui/spinner";
import { BotField } from "~/features/bots/bot-field";
import { MemberPicker } from "~/features/groups/member-picker";
import { useCreateGroup } from "~/features/groups/use-create-group";

export function CreateGroupForm() {
  const form = useCreateGroup();

  return (
    <form onSubmit={form.submit} className="flex min-h-0 flex-col">
      <DialogHeader>
        <DialogTitle>New group</DialogTitle>
        <DialogDescription>
          Pick 2 to 10 bots. Mention one with @name, or write to all and they decide who answers.
        </DialogDescription>
      </DialogHeader>
      <DialogPanel>
        <BotField label="Name">
          <InputGroup>
            <InputGroupInput
              autoFocus
              aria-label="Name"
              placeholder="Launch"
              maxLength={60}
              value={form.name}
              onChange={(event) => form.setName(event.currentTarget.value)}
            />
          </InputGroup>
        </BotField>
        <BotField label={`Bots (${form.selected.length})`}>
          <MemberPicker bots={form.bots} selected={form.selected} onToggle={form.toggle} />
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
