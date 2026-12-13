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
import { BotPicture } from "~/features/bots/bot-picture";
import { PictureColorPicker } from "~/features/bots/picture-color-picker";
import { PictureShapePicker } from "~/features/bots/picture-shape-picker";
import { useCreateBot } from "~/features/bots/use-create-bot";
import { ProviderModelPicker } from "~/features/composer/provider-model-picker";

export function CreateBotForm() {
  const form = useCreateBot();
  const previewName = form.name.trim() || "Bot";

  return (
    <form onSubmit={form.submit} className="flex min-h-0 flex-col">
      <DialogHeader>
        <DialogTitle>New bot</DialogTitle>
        <DialogDescription>
          It says hello and asks what job to do. You set the job in the chat.
        </DialogDescription>
      </DialogHeader>
      <DialogPanel>
        <div className="flex items-end gap-4">
          <BotPicture
            name={previewName}
            shape={form.shape}
            color={form.color}
            className="size-14"
          />
          <div className="min-w-0 flex-1">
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
          </div>
        </div>
        <BotField label="Picture">
          <div className="flex flex-col gap-2">
            <PictureShapePicker
              name={previewName}
              shape={form.shape}
              color={form.color}
              onChange={form.setShape}
            />
            <PictureColorPicker color={form.color} onChange={form.setColor} />
          </div>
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
