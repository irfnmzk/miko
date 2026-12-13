import { useState } from "react";

import { InputGroup, InputGroupInput } from "~/components/ui/input-group";

export function InlineTextField({
  label,
  value,
  placeholder,
  onSave,
}: {
  label: string;
  value: string;
  placeholder?: string;
  onSave: (value: string) => void;
}) {
  const [draft, setDraft] = useState(value);

  function commit() {
    const next = draft.trim();
    if (next === value) return;
    onSave(next);
  }

  return (
    <InputGroup variant="ghost" className="w-full">
      <InputGroupInput
        aria-label={label}
        className="text-center"
        placeholder={placeholder}
        maxLength={60}
        value={draft}
        onChange={(event) => setDraft(event.currentTarget.value)}
        onBlur={commit}
        onKeyDown={(event) => {
          if (event.key === "Enter") event.currentTarget.blur();
          if (event.key === "Escape") {
            setDraft(value);
            event.currentTarget.blur();
          }
        }}
      />
    </InputGroup>
  );
}
