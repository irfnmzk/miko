import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { type SecretFieldRow, valueInputKind } from "~/features/vault/secret-form";

export function SecretValueInput({
  row,
  onChange,
}: {
  row: SecretFieldRow;
  onChange: (value: string) => void;
}) {
  const kind = valueInputKind(row);
  const label = row.name === "" ? "Value" : `Value of ${row.name}`;
  const placeholder = row.stored ? "Unchanged" : "Value";

  if (kind === "file") {
    return (
      <textarea
        aria-label={label}
        placeholder={row.stored ? "Unchanged" : "File contents"}
        value={row.value}
        rows={4}
        autoComplete="off"
        autoCapitalize="off"
        autoCorrect="off"
        spellCheck={false}
        onChange={(event) => onChange(event.currentTarget.value)}
        className="min-h-20 w-full resize-y rounded-[var(--control-radius)] border border-input bg-background px-2.5 py-1.5 font-mono text-xs text-foreground shadow-xs/5 outline-none placeholder:text-placeholder focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/24 dark:bg-input/32"
      />
    );
  }

  return (
    <InputGroup>
      <InputGroupInput
        aria-label={label}
        type={kind === "hidden" ? "password" : "text"}
        placeholder={placeholder}
        value={row.value}
        autoComplete={kind === "hidden" ? "new-password" : "off"}
        autoCapitalize="off"
        autoCorrect="off"
        spellCheck={false}
        onChange={(event) => onChange(event.currentTarget.value)}
      />
    </InputGroup>
  );
}
