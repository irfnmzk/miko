import { Dialog } from "@base-ui/react/dialog";

import type { StandaloneJoin } from "~/api/types";
import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Spinner } from "~/components/ui/spinner";
import { CopyBlock } from "~/features/computers/copy-block";
import { useAddStandalone } from "~/features/computers/use-add-standalone";
import { showAddStandalone, useComputerDialogsStore } from "~/state/computer-dialogs-store";

function NameForm() {
  const adding = useAddStandalone();

  return (
    <form onSubmit={adding.submit}>
      <DialogHeader>
        <DialogTitle>Add a standalone computer</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <p className="text-sm text-muted-foreground">
          A computer that runs on any Docker or Kubernetes host and connects to miko by itself.
        </p>
        <label className="flex flex-col gap-1.5">
          <span className="text-xs font-medium text-muted-foreground">Name</span>
          <InputGroup>
            <InputGroupInput
              autoFocus
              value={adding.name}
              placeholder="laptop"
              spellCheck={false}
              autoCapitalize="off"
              onChange={(event) => adding.setName(event.currentTarget.value)}
            />
          </InputGroup>
        </label>
        {adding.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {adding.error}
          </p>
        ) : null}
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        <Button type="submit" disabled={adding.busy || !adding.complete}>
          {adding.busy ? <Spinner /> : null}
          Continue
        </Button>
      </DialogFooter>
    </form>
  );
}

function JoinCommands({ join }: { join: StandaloneJoin }) {
  return (
    <>
      <DialogHeader>
        <DialogTitle>Start {join.computer.name}</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <p className="text-sm text-muted-foreground">
          Run one of these where the computer should run. The join token works once, for an hour.
        </p>
        <CopyBlock label="Docker" text={join.docker} />
        <CopyBlock label="Podman" text={join.podman} />
        <CopyBlock label="Kubernetes" text={join.kubernetes} />
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" />}>Done</Dialog.Close>
      </DialogFooter>
    </>
  );
}

export function StandaloneDialog() {
  const open = useComputerDialogsStore((state) => state.addingStandalone);
  const join = useComputerDialogsStore((state) => state.join);
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next) showAddStandalone(false);
      }}
    >
      <DialogPopup className="max-w-2xl">
        {join ? <JoinCommands join={join} /> : open ? <NameForm /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
