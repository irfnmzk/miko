import { InlineTextField } from "~/features/bots/inline-text-field";

export function NameFieldRow({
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
  return (
    <li className="flex min-w-0 flex-col gap-1.5 px-4 py-3 sm:flex-row sm:items-center sm:gap-4">
      <span className="shrink-0 text-sm text-foreground sm:w-40">{label}</span>
      <div className="min-w-0 flex-1">
        <InlineTextField
          key={value}
          label={label}
          value={value}
          placeholder={placeholder}
          onSave={onSave}
        />
      </div>
    </li>
  );
}
