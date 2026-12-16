import type { SecretFormField } from "~/features/cards/secret-form-fields";

const inputClassName =
  "w-full min-w-0 rounded-xl border border-border bg-background px-3 text-base text-foreground outline-none placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring sm:text-sm";

export function SecretFormFieldInput({
  field,
  value,
  onChange,
}: {
  field: SecretFormField;
  value: string;
  onChange: (value: string) => void;
}) {
  const id = `secret-field-${field.name}`;
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <label htmlFor={id} className="text-label text-muted-foreground">
        {field.label}
      </label>
      {field.input === "file" ? (
        <textarea
          id={id}
          value={value}
          rows={4}
          autoComplete="off"
          spellCheck={false}
          placeholder="Paste the file's contents"
          onChange={(event) => onChange(event.currentTarget.value)}
          className={`${inputClassName} min-h-20 resize-y py-2 font-mono text-xs sm:text-xs`}
        />
      ) : (
        <input
          id={id}
          type={field.input}
          value={value}
          autoComplete={field.autoComplete}
          autoCapitalize="off"
          autoCorrect="off"
          spellCheck={false}
          placeholder={field.optional ? "Optional" : undefined}
          onChange={(event) => onChange(event.currentTarget.value)}
          className={`${inputClassName} h-9`}
        />
      )}
    </div>
  );
}
