import { type FormEvent, useState } from "react";

import { addComputer, describeError } from "~/api/client";
import {
  defaultSize,
  isComputerName,
  type SizeForm,
  sizeNumbers,
} from "~/features/computers/computer-form";
import { isCloud, roomText } from "~/features/computers/machine-text";
import { showNewComputer } from "~/state/computer-dialogs-store";
import { useComputersStore } from "~/state/computers-store";

export function useNewComputer() {
  const machines = useComputersStore((state) => state.machines);
  const [name, setName] = useState("");
  const [machineId, setMachineId] = useState(machines[0]?.id ?? "");
  const [size, setSize] = useState<SizeForm>(defaultSize);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const machine = machines.find((each) => each.id === machineId);
  const sized = !isCloud(machine);
  const numbers = sized ? sizeNumbers(size) : { cpus: 0, memoryMb: 0 };
  const complete = isComputerName(name) && machineId !== "" && numbers !== null;

  async function create() {
    if (numbers === null) return;
    setBusy(true);
    setError(null);
    try {
      await addComputer({ name: name.trim(), machineId, ...numbers });
      showNewComputer(false);
    } catch (caught) {
      setError(describeError(caught, "Could not create the computer."));
    } finally {
      setBusy(false);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (!busy && complete) void create();
  }

  return {
    room: roomText(machine),
    machines,
    sized,
    name,
    setName,
    machineId,
    setMachineId,
    size,
    changeSize: (next: Partial<SizeForm>) => setSize((previous) => ({ ...previous, ...next })),
    busy,
    error,
    complete,
    submit,
  };
}
