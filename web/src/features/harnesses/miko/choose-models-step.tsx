import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogTitle } from "~/components/ui/dialog-title";
import { ModelSearch } from "~/features/harnesses/miko/model-search";
import { useModelBrowser } from "~/features/harnesses/miko/use-model-browser";

export function ChooseModelsStep({ onDone }: { onDone: () => void }) {
  const browser = useModelBrowser();
  const count = browser.added.length;
  return (
    <>
      <DialogHeader>
        <DialogTitle>Add models</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <p className="text-sm text-muted-foreground">
          Add the models your bots should use. They show in the model picker.
        </p>
        <ModelSearch browser={browser} />
      </DialogPanel>
      <DialogFooter>
        <Button type="button" disabled={count === 0} onClick={onDone}>
          {count === 0 ? "Done" : `Done (${count} added)`}
        </Button>
      </DialogFooter>
    </>
  );
}
