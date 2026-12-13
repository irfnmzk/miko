import { GitBranchIcon } from "lucide-react";

import { composerControlClassName } from "~/features/chat/composer-control-classes";
import { cn } from "~/lib/utils";

export function WorktreeBranchInput({
  label,
  prefix,
  value,
  placeholder,
  onValueChange,
  className,
}: {
  label: string;
  prefix?: string;
  value: string;
  placeholder: string;
  onValueChange: (value: string) => void;
  className?: string;
}) {
  return (
    <label
      className={cn(
        composerControlClassName("xs", "min-w-0 shrink cursor-text focus-within:bg-accent"),
        className,
      )}
      data-composer-context-control
    >
      <GitBranchIcon className="size-3 shrink-0" />
      {prefix ? <span className="shrink-0">{prefix}</span> : null}
      <input
        aria-label={label}
        value={value}
        placeholder={placeholder}
        spellCheck={false}
        autoComplete="off"
        onChange={(event) => onValueChange(event.target.value)}
        className="field-sizing-content min-w-12 max-w-[240px] bg-transparent text-inherit outline-none placeholder:text-placeholder"
      />
    </label>
  );
}
