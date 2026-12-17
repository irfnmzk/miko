import { SearchIcon } from "lucide-react";

import { InputGroup, InputGroupInput } from "~/components/ui/input-group";

export function ListSearchField({
  query,
  onQueryChange,
  label,
}: {
  query: string;
  onQueryChange: (query: string) => void;
  label: string;
}) {
  return (
    <InputGroup>
      <SearchIcon aria-hidden className="ms-2.5 size-4 shrink-0 text-muted-foreground" />
      <InputGroupInput
        type="search"
        value={query}
        onChange={(event) => onQueryChange(event.currentTarget.value)}
        placeholder={label}
        aria-label={label}
        autoFocus
      />
    </InputGroup>
  );
}
