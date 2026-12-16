import { type FormEvent, useState } from "react";

import { addStandalone, describeError } from "~/api/client";
import { isComputerName } from "~/features/computers/computer-form";
import { showJoin } from "~/state/computer-dialogs-store";

export function useAddStandalone() {
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function add() {
    setBusy(true);
    setError(null);
    try {
      showJoin(await addStandalone(name.trim()));
    } catch (caught) {
      setError(describeError(caught, "Could not add the computer."));
    } finally {
      setBusy(false);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (!busy && isComputerName(name)) void add();
  }

  return { name, setName, busy, error, complete: isComputerName(name), submit };
}
