import { Combobox as ComboboxPrimitive } from "@base-ui/react/combobox";
import { CheckIcon, ChevronDownIcon } from "lucide-react";
import { useState } from "react";

import { Button } from "~/components/ui/button";
import { ComboboxEmpty } from "~/components/ui/combobox-empty";
import { ComboboxItem } from "~/components/ui/combobox-item";
import { ComboboxList } from "~/components/ui/combobox-list";
import { ComboboxPopup } from "~/components/ui/combobox-popup";
import { ComboboxSearchInput } from "~/components/ui/combobox-search-input";
import {
  type CodeBlockLanguage,
  codeBlockLanguages,
  codeLanguageEntry,
  codeLanguageLabel,
  filterCodeLanguages,
  languageFileName,
} from "~/features/composer/code-languages";
import { FileEntryIcon } from "~/features/files/file-entry-icon";
import type { Appearance } from "~/lib/use-appearance";

function pickerItems(current: string): readonly CodeBlockLanguage[] {
  if (codeBlockLanguages.some((entry) => entry.id === current)) return codeBlockLanguages;
  return [{ id: current, label: current }, ...codeBlockLanguages];
}

export function CodeBlockLanguagePicker({
  language,
  appearance,
  disabled,
  onChange,
}: {
  language: string;
  appearance: Appearance;
  disabled: boolean;
  onChange: (language: string) => void;
}) {
  const [query, setQuery] = useState("");
  const current = codeLanguageEntry(language)?.id ?? language;
  const items = pickerItems(current);
  const selected = items.find((entry) => entry.id === current) ?? null;
  const label = codeLanguageLabel(language);

  return (
    <span className="-ml-1.5 flex min-w-0">
      <ComboboxPrimitive.Root<CodeBlockLanguage>
        items={items}
        filteredItems={filterCodeLanguages(items, query)}
        autoHighlight
        itemToStringLabel={(entry) => entry.label}
        isItemEqualToValue={(left, right) => left.id === right.id}
        value={selected}
        onOpenChange={(open) => {
          if (!open) setQuery("");
        }}
        onValueChange={(entry) => {
          if (entry && entry.id !== current) onChange(entry.id);
        }}
      >
        <ComboboxPrimitive.Trigger
          data-slot="combobox-trigger"
          render={
            <Button
              type="button"
              variant="ghost-muted"
              size="xs"
              disabled={disabled}
              aria-label={`Code language: ${label}`}
            />
          }
        >
          <FileEntryIcon
            path={languageFileName(current)}
            appearance={appearance}
            className="size-3.5"
          />
          <span className="max-w-40 truncate">{label}</span>
          <ChevronDownIcon className="opacity-60" />
        </ComboboxPrimitive.Trigger>
        <ComboboxPopup align="start" className="w-56">
          <ComboboxSearchInput
            aria-label="Search languages"
            placeholder="Search languages"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
          />
          <ComboboxEmpty>No matching languages.</ComboboxEmpty>
          <ComboboxList>
            {(entry: CodeBlockLanguage) => (
              <ComboboxItem key={entry.id || "plain"} value={entry}>
                <FileEntryIcon
                  path={languageFileName(entry.id)}
                  appearance={appearance}
                  className="size-3.5"
                />
                <span className="min-w-0 flex-1 truncate">{entry.label}</span>
                {entry.id === current ? <CheckIcon className="ml-auto" /> : null}
              </ComboboxItem>
            )}
          </ComboboxList>
        </ComboboxPopup>
      </ComboboxPrimitive.Root>
    </span>
  );
}
