import { Dialog } from "@base-ui/react/dialog";

import { ConnectionAuthOAuth } from "~/api/types";
import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Spinner } from "~/components/ui/spinner";
import { composioUrl, suggestsComposio } from "~/features/connections/composio";
import { ConnectionIcon } from "~/features/connections/connection-icon";
import { useAddConnection } from "~/features/connections/use-add-connection";
import { showAddConnection, useSettingsStore } from "~/state/settings-store";

function AddConnectionForm() {
  const adding = useAddConnection();
  const check = adding.check;
  const connectLabel = check?.authKind === ConnectionAuthOAuth ? "Sign in" : "Connect";

  return (
    <form
      onSubmit={(event) => {
        if (check === null) {
          adding.submit(event);
          return;
        }
        event.preventDefault();
        adding.connect();
      }}
    >
      <DialogHeader>
        <DialogTitle>Add MCP server</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <InputGroup>
          <InputGroupInput
            autoFocus
            type="url"
            aria-label="Server URL"
            placeholder="https://example.com/mcp"
            value={adding.url}
            onChange={(event) => adding.setUrl(event.currentTarget.value)}
          />
        </InputGroup>
        {check ? (
          <div className="flex items-center gap-3 rounded-lg border border-border/60 bg-card/40 px-3 py-2.5">
            <ConnectionIcon icon={check.icon} className="size-6" />
            <span className="flex min-w-0 flex-1 flex-col">
              <span className="truncate text-sm font-medium">{check.title}</span>
              <span className="truncate text-xs text-muted-foreground">{check.domain}</span>
            </span>
            <Button type="submit" size="sm" disabled={adding.signingIn}>
              {adding.signingIn ? <Spinner /> : null}
              {adding.waiting ? "Waiting…" : connectLabel}
            </Button>
          </div>
        ) : null}
        {adding.error ? (
          <div role="alert" className="flex flex-col items-start gap-2 text-sm">
            <p className="text-destructive-foreground">{adding.error}</p>
            {suggestsComposio(adding.error) ? (
              <Button
                size="xs"
                variant="outline"
                type="button"
                onClick={() => adding.tryInstead(composioUrl)}
              >
                Use Composio
              </Button>
            ) : null}
          </div>
        ) : null}
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        {check === null ? (
          <Button type="submit" disabled={adding.checking || adding.url.trim() === ""}>
            {adding.checking ? <Spinner /> : null}
            Continue
          </Button>
        ) : null}
      </DialogFooter>
    </form>
  );
}

export function AddConnectionDialog() {
  const open = useSettingsStore((state) => state.adding);
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next) showAddConnection(false);
      }}
    >
      <DialogPopup className="max-w-md">{open ? <AddConnectionForm /> : null}</DialogPopup>
    </Dialog.Root>
  );
}
