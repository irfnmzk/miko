import { Dialog } from "@base-ui/react/dialog";

import { CommandGroupLabel } from "~/components/ui/command-group-label";
import { CommandInput } from "~/components/ui/command-input";
import { AddProjectFooter } from "~/features/projects/add-project-footer";
import { AddProjectSubmitButton } from "~/features/projects/add-project-submit-button";
import { BrowseItemRow } from "~/features/projects/browse-item-row";
import { ProjectListSection } from "~/features/projects/project-list-section";
import { useAddProjectDialog } from "~/features/projects/use-add-project-dialog";

const modifierLabel = navigator.platform.toLowerCase().includes("mac") ? "⌘" : "Ctrl";

export function AddProjectDialogContent() {
  const dialog = useAddProjectDialog();
  const shortcutLabel = dialog.hasHighlightedItem ? `${modifierLabel} Enter` : "Enter";

  return (
    <>
      <Dialog.Title className="sr-only">Add project</Dialog.Title>
      <div className="relative">
        <CommandInput
          aria-label="Project path"
          placeholder="Enter project path (e.g. ~/projects/my-app)"
          value={dialog.query}
          onChange={(event) => dialog.changeQuery(event.target.value)}
          onKeyDown={dialog.handleKeyDown}
          inputClassName={dialog.hasHighlightedItem ? "pe-30!" : "pe-24!"}
        />
        <AddProjectSubmitButton
          disabled={!dialog.canSubmit}
          submitting={dialog.submitting}
          shortcutLabel={shortcutLabel}
          onSubmit={() => void dialog.submit()}
        />
      </div>
      {dialog.error ? (
        <p className="px-[var(--command-content-inset)] pb-2 text-destructive-foreground text-sm">
          {dialog.error}
        </p>
      ) : null}
      <div className="relative flex max-h-[min(28rem,70vh)] min-h-0 flex-col overflow-hidden rounded-t-xl bg-transparent">
        <div role="listbox" aria-label="Directories" className="min-h-0 overflow-y-auto p-2">
          <CommandGroupLabel>Directories</CommandGroupLabel>
          {dialog.items.map((item, index) => (
            <BrowseItemRow
              key={item.key}
              item={item}
              highlighted={dialog.highlightedIndex === index}
              onHighlight={() => dialog.setHighlightedIndex(index)}
              onSelect={() => dialog.browse(item)}
            />
          ))}
          {dialog.items.length === 0 ? (
            <p className="p-2 text-center text-muted-foreground text-sm">
              {dialog.loading ? "Loading folders…" : (dialog.listingError ?? "No folders here.")}
            </p>
          ) : null}
          <ProjectListSection />
        </div>
      </div>
      <AddProjectFooter enterLabel={dialog.hasHighlightedItem ? "Open" : "Add"} />
    </>
  );
}
