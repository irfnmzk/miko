import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import type { SizeForm } from "~/features/computers/computer-form";

function NumberField({
  label,
  value,
  onChange,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <label className="flex min-w-0 flex-1 flex-col gap-1.5">
      <span className="text-xs font-medium text-muted-foreground">{label}</span>
      <InputGroup>
        <InputGroupInput
          inputMode="decimal"
          value={value}
          onChange={(event) => onChange(event.currentTarget.value)}
        />
      </InputGroup>
    </label>
  );
}

export function SizeFields({
  form,
  onChange,
}: {
  form: SizeForm;
  onChange: (next: Partial<SizeForm>) => void;
}) {
  return (
    <div className="flex gap-3">
      <NumberField label="CPUs" value={form.cpus} onChange={(cpus) => onChange({ cpus })} />
      <NumberField
        label="Memory (GB)"
        value={form.memoryGb}
        onChange={(memoryGb) => onChange({ memoryGb })}
      />
    </div>
  );
}
