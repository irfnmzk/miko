import type { ReactNode } from "react";

import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";
import type { ComputerForm, Runtime } from "~/features/computers/use-add-computer";

const runtimes: { value: Runtime; label: string }[] = [
  { value: "docker", label: "Docker" },
  { value: "podman", label: "Podman" },
];

function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="flex min-w-0 flex-col gap-1.5">
      <span className="text-xs font-medium text-muted-foreground">{label}</span>
      {children}
    </label>
  );
}

function TextInput({
  value,
  placeholder,
  autoFocus,
  onChange,
}: {
  value: string;
  placeholder?: string;
  autoFocus?: boolean;
  onChange: (value: string) => void;
}) {
  return (
    <InputGroup>
      <InputGroupInput
        autoFocus={autoFocus}
        value={value}
        placeholder={placeholder}
        spellCheck={false}
        autoCapitalize="off"
        onChange={(event) => onChange(event.currentTarget.value)}
      />
    </InputGroup>
  );
}

export function ComputerFields({
  form,
  onChange,
}: {
  form: ComputerForm;
  onChange: (next: Partial<ComputerForm>) => void;
}) {
  return (
    <div className="flex flex-col gap-3">
      <Field label="Name">
        <TextInput
          autoFocus
          value={form.name}
          placeholder="Spare laptop"
          onChange={(name) => onChange({ name })}
        />
      </Field>
      <div className="flex gap-3">
        <div className="min-w-0 flex-1">
          <Field label="Host">
            <TextInput
              value={form.host}
              placeholder="laptop.local or 192.168.1.20"
              onChange={(host) => onChange({ host })}
            />
          </Field>
        </div>
        <div className="w-20">
          <Field label="Port">
            <TextInput value={form.port} onChange={(port) => onChange({ port })} />
          </Field>
        </div>
      </div>
      <Field label="User">
        <TextInput value={form.user} placeholder="you" onChange={(user) => onChange({ user })} />
      </Field>
      <div className="flex flex-col gap-1.5">
        <span className="text-xs font-medium text-muted-foreground">Containers</span>
        <ToggleGroup
          aria-label="Containers"
          value={[form.runtime]}
          onValueChange={(values) => {
            const next = runtimes.find((each) => each.value === values[0]);
            if (next !== undefined) onChange({ runtime: next.value });
          }}
        >
          {runtimes.map((each) => (
            <ToggleGroupItem key={each.value} value={each.value} size="sm">
              {each.label}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
      </div>
    </div>
  );
}
