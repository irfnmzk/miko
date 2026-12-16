import { type FormEvent, useState } from "react";

import { describeError, updateComputer } from "~/api/client";
import type { Computer } from "~/api/types";
import { type SizeForm, sizeFormOf, sizeNumbers } from "~/features/computers/computer-form";
import { roomText } from "~/features/computers/machine-text";
import { useComputersStore } from "~/state/computers-store";
import { showResize } from "~/state/computer-dialogs-store";

export function useResizeComputer(computer: Computer) {
  const [size, setSize] = useState<SizeForm>(sizeFormOf(computer.cpus, computer.memoryMb));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const numbers = sizeNumbers(size);
  const machine = useComputersStore((state) =>
    state.machines.find((each) => each.id === computer.machineId),
  );

  async function save() {
    if (numbers === null) return;
    setBusy(true);
    setError(null);
    try {
      await updateComputer(computer.id, numbers);
      showResize(null);
    } catch (caught) {
      setError(describeError(caught, "Could not resize the computer."));
    } finally {
      setBusy(false);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (!busy && numbers !== null) void save();
  }

  return {
    room: roomText(machine, computer.cpus, computer.memoryMb),
    size,
    changeSize: (next: Partial<SizeForm>) => setSize((previous) => ({ ...previous, ...next })),
    busy,
    error,
    complete: numbers !== null,
    submit,
  };
}
