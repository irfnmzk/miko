import { Dialog } from "@base-ui/react/dialog";

import { CommandGroupLabel } from "~/components/ui/command-group-label";
import { CommandInput } from "~/components/ui/command-input";
import { FilePickerFooter } from "~/features/files/file-picker-footer";
import { FilePickerRow } from "~/features/files/file-picker-row";
import { useFilePicker } from "~/features/files/use-file-picker";

export function FilePickerContent({
  sessionId,
  groupLabel,
}: {
  sessionId: string;
  groupLabel: string;
}) {
  const picker = useFilePicker(sessionId);
  return (
    <>
      <Dialog.Title className="sr-only">File picker</Dialog.Title>
      <CommandInput
        aria-label="Search files"
        placeholder="Search files…"
        value={picker.query}
        onChange={(event) => picker.changeQuery(event.target.value)}
        onKeyDown={picker.handleKeyDown}
      />
      <div className="relative flex max-h-[min(28rem,70vh)] min-h-0 flex-col overflow-hidden rounded-t-xl bg-transparent">
        <div
          role="listbox"
          aria-label="Files"
          className="min-h-0 overflow-y-auto p-2"
          data-testid="file-picker"
        >
          {picker.matches.length > 0 ? (
            <>
              <CommandGroupLabel>{groupLabel}</CommandGroupLabel>
              {picker.matches.map((match, index) => (
                <FilePickerRow
                  key={match.path}
                  match={match}
                  highlightMatches={picker.highlightMatches}
                  highlighted={picker.highlightedIndex === index}
                  onHighlight={() => picker.setHighlightedIndex(index)}
                  onSelect={() => picker.open(match.path)}
                />
              ))}
            </>
          ) : (
            <div className="py-10 text-center text-sm text-muted-foreground">
              {picker.emptyStateMessage}
            </div>
          )}
        </div>
      </div>
      <FilePickerFooter />
    </>
  );
}
