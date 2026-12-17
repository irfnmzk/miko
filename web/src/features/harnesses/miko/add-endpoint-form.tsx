import { Dialog } from "@base-ui/react/dialog";

import type { ModelEndpoint } from "~/api/types";
import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogTitle } from "~/components/ui/dialog-title";
import { Spinner } from "~/components/ui/spinner";
import { isLocalEndpoint } from "~/features/harnesses/miko/endpoint-presets";
import { EndpointFormField } from "~/features/harnesses/miko/endpoint-form-field";
import { ProviderMenu } from "~/features/harnesses/miko/provider-menu";
import { useAddEndpoint } from "~/features/harnesses/miko/use-add-endpoint";

export function AddEndpointForm({ onAdded }: { onAdded: (endpoint: ModelEndpoint) => void }) {
  const adding = useAddEndpoint(onAdded);
  const isOther = adding.chosen === null;

  return (
    <form onSubmit={adding.submit}>
      <DialogHeader>
        <DialogTitle>Connect a model provider</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <div className="flex flex-col gap-3">
          <ProviderMenu
            providers={adding.providers}
            chosen={adding.chosen}
            onChoose={adding.choose}
          />
          {isOther ? (
            <>
              <EndpointFormField
                label="Base URL"
                value={adding.form.baseUrl}
                placeholder="http://localhost:11434/v1"
                onChange={adding.changeBaseUrl}
              />
              <EndpointFormField
                label="Name"
                value={adding.form.name}
                placeholder="My endpoint"
                onChange={(name) => adding.change({ name })}
              />
              {adding.detected ? (
                <p className="text-xs text-muted-foreground">
                  Recognized as {adding.detected.name}.
                </p>
              ) : null}
            </>
          ) : null}
          <EndpointFormField
            label="API key"
            value={adding.form.apiKey}
            placeholder={
              isLocalEndpoint(adding.form.baseUrl)
                ? "Leave empty if it needs none"
                : "Paste the key"
            }
            secret
            onChange={(apiKey) => adding.change({ apiKey })}
          />
          <p className="text-xs text-muted-foreground">
            miko lists the models to check the key, then keeps the key encrypted.
          </p>
        </div>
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
          Connect
        </Button>
      </DialogFooter>
    </form>
  );
}
