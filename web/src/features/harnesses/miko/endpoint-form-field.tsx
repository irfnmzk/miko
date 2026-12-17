import { InputGroup, InputGroupInput } from "~/components/ui/input-group";

export function EndpointFormField({
  label,
  value,
  placeholder,
  secret,
  onChange,
}: {
  label: string;
  value: string;
  placeholder: string;
  secret?: boolean;
  onChange: (value: string) => void;
}) {
  return (
    <label className="flex min-w-0 flex-col gap-1.5">
      <span className="text-label text-muted-foreground">{label}</span>
      <InputGroup>
        <InputGroupInput
          type={secret ? "password" : "text"}
          autoComplete="off"
          value={value}
          placeholder={placeholder}
          spellCheck={false}
          autoCapitalize="off"
          onChange={(event) => onChange(event.currentTarget.value)}
        />
      </InputGroup>
    </label>
  );
}
