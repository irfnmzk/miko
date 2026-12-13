import type { Ref } from "react";

import { InputGroup, InputGroupInput } from "~/components/ui/input-group";

export function FileSearchField({
  ref,
  value,
  onValueChange,
  onClose,
}: {
  ref: Ref<HTMLInputElement>;
  value: string;
  onValueChange: (value: string) => void;
  onClose: () => void;
}) {
  return (
    <InputGroup variant="ghost" className="h-7 min-w-0 flex-1">
      <InputGroupInput
        ref={ref}
        type="text"
        role="searchbox"
        name="session-files-search"
        value={value}
        aria-label="Search session files"
        placeholder="Search files"
        spellCheck={false}
        onChange={(event) => onValueChange(event.target.value)}
        onKeyDown={(event) => {
          if (event.key !== "Escape" || event.nativeEvent.isComposing) return;
          if (value || event.repeat) {
            event.preventDefault();
            event.stopPropagation();
            if (value) onClose();
            return;
          }
          onClose();
          event.currentTarget.blur();
        }}
      />
    </InputGroup>
  );
}
