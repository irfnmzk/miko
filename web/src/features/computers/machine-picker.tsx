import { Combobox as ComboboxPrimitive } from "@base-ui/react/combobox";
import { CheckIcon, ChevronDownIcon } from "lucide-react";

import type { Machine } from "~/api/types";
import { Button } from "~/components/ui/button";
import { ComboboxEmpty } from "~/components/ui/combobox-empty";
import { ComboboxItem } from "~/components/ui/combobox-item";
import { ComboboxList } from "~/components/ui/combobox-list";
import { ComboboxPopup } from "~/components/ui/combobox-popup";
import { ComboboxSearchInput } from "~/components/ui/combobox-search-input";
import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";
import { filterMachines, freeText, machineSearchFrom } from "~/features/computers/machine-text";
import { useMachineSearch } from "~/features/computers/use-machine-search";

interface MachinePickerProps {
  machines: Machine[];
  machineId: string;
  onChange: (machineId: string) => void;
}

function MachineToggles({ machines, machineId, onChange }: MachinePickerProps) {
  return (
    <ToggleGroup
      aria-label="Machine"
      value={[machineId]}
      onValueChange={(values) => {
        if (values[0] !== undefined) onChange(values[0]);
      }}
    >
      {machines.map((machine) => (
        <ToggleGroupItem key={machine.id} value={machine.id} size="sm">
          {machine.name}
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  );
}

function MachineSearch({ machines, machineId, onChange }: MachinePickerProps) {
  const search = useMachineSearch();
  const selected = machines.find((machine) => machine.id === machineId) ?? null;

  return (
    <ComboboxPrimitive.Root<Machine>
      items={machines}
      filteredItems={filterMachines(machines, search.query)}
      autoHighlight
      itemToStringLabel={(machine) => machine.name}
      isItemEqualToValue={(left, right) => left.id === right.id}
      value={selected}
      onOpenChange={(open) => {
        if (!open) search.clear();
      }}
      onValueChange={(machine) => {
        if (machine) onChange(machine.id);
      }}
    >
      <ComboboxPrimitive.Trigger
        render={<Button type="button" variant="outline" className="justify-between" />}
      >
        <span className="truncate">{selected?.name ?? "Pick a machine"}</span>
        <ChevronDownIcon className="opacity-60" />
      </ComboboxPrimitive.Trigger>
      <ComboboxPopup align="start" className="w-72">
        <ComboboxSearchInput
          placeholder="Search machines"
          value={search.query}
          onChange={(event) => search.setQuery(event.target.value)}
        />
        <ComboboxEmpty>No matching machines.</ComboboxEmpty>
        <ComboboxList>
          {(machine: Machine) => (
            <ComboboxItem key={machine.id} value={machine}>
              <span className="min-w-0 flex-1 truncate">{machine.name}</span>
              <span className="shrink-0 text-xs text-muted-foreground">{freeText(machine)}</span>
              {machine.id === machineId ? <CheckIcon /> : null}
            </ComboboxItem>
          )}
        </ComboboxList>
      </ComboboxPopup>
    </ComboboxPrimitive.Root>
  );
}

export function MachinePicker(props: MachinePickerProps) {
  if (props.machines.length >= machineSearchFrom) return <MachineSearch {...props} />;
  return <MachineToggles {...props} />;
}
