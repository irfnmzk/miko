import { Dialog } from "@base-ui/react/dialog";

import type { Group } from "~/api/types";
import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogTitle } from "~/components/ui/dialog-title";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { useRenameGroup } from "~/features/groups/use-rename-group";

export function RenameGroupForm({ group }: { group: Group }) {
  const form = useRenameGroup(group);

  return (
    <form onSubmit={form.submit}>
      <DialogHeader>
        <DialogTitle>Rename group</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <InputGroup>
          <InputGroupInput
            autoFocus
            aria-label="Name"
            maxLength={60}
            value={form.name}
            onChange={(event) => form.setName(event.currentTarget.value)}
          />
        </InputGroup>
        {form.error ? (
          <p role="alert" className="text-xs text-destructive-foreground">
            {form.error}
          </p>
        ) : null}
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        <Button type="submit" disabled={!form.canSave}>
          Save
        </Button>
      </DialogFooter>
    </form>
  );
}
