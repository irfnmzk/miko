import { CommandItem } from "~/components/ui/command-item";
import { PickerRowContent } from "~/components/ui/picker-row-content";
import { FileEntryIcon } from "~/features/files/file-entry-icon";
import type { FilePickerMatch } from "~/features/files/file-picker-matches";
import { HighlightedFuzzyText } from "~/features/files/highlighted-fuzzy-text";
import { useAppearance } from "~/lib/use-appearance";

export function FilePickerRow({
  match,
  highlightMatches,
  highlighted,
  onHighlight,
  onSelect,
}: {
  match: FilePickerMatch;
  highlightMatches: boolean;
  highlighted: boolean;
  onHighlight: () => void;
  onSelect: () => void;
}) {
  const appearance = useAppearance();
  return (
    <CommandItem
      highlighted={highlighted}
      onMouseMove={onHighlight}
      onMouseDown={(event) => event.preventDefault()}
      onClick={onSelect}
      className="cursor-pointer"
      data-file-picker-path={match.path}
    >
      <PickerRowContent
        icon={<FileEntryIcon path={match.path} appearance={appearance} />}
        title={
          <>
            <span className="truncate">
              <HighlightedFuzzyText
                active={highlightMatches}
                value={match.name}
                indices={match.nameMatchIndices}
              />
            </span>
            <span className="min-w-0 max-w-[45%] shrink-0 truncate text-muted-foreground/70 text-xs">
              <HighlightedFuzzyText
                active={highlightMatches}
                value={match.path}
                indices={match.pathMatchIndices}
              />
            </span>
          </>
        }
      />
    </CommandItem>
  );
}
