import { type FormEvent, useEffect, useState } from "react";

import { addMachine, describeError, machineAccess, scanMachine } from "~/api/client";
import type { MachineAccess, ScanMachineResponse } from "~/api/types";
import { showAddMachine } from "~/state/settings-store";

export type Runtime = "docker" | "podman";

export interface MachineForm {
  name: string;
  host: string;
  port: string;
  user: string;
  runtime: Runtime;
}

const emptyForm: MachineForm = { name: "", host: "", port: "22", user: "", runtime: "docker" };

export function portNumber(port: string): number {
  const parsed = Number.parseInt(port.trim(), 10);
  return Number.isNaN(parsed) ? 0 : parsed;
}

export function isFormComplete(form: MachineForm): boolean {
  return form.name.trim() !== "" && form.host.trim() !== "" && form.user.trim() !== "";
}

export function useAddMachine() {
  const [form, setForm] = useState<MachineForm>(emptyForm);
  const [access, setAccess] = useState<MachineAccess | null>(null);
  const [scan, setScan] = useState<ScanMachineResponse | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let current = true;
    machineAccess()
      .then((loaded) => {
        if (current) setAccess(loaded);
      })
      .catch((caught: unknown) => {
        if (current) setError(describeError(caught, "Could not load miko's key."));
      });
    return () => {
      current = false;
    };
  }, []);

  function change(next: Partial<MachineForm>) {
    setForm((previous) => ({ ...previous, ...next }));
    if ("host" in next || "port" in next) setScan(null);
    setError(null);
  }

  async function attempt(action: () => Promise<void>, fallback: string) {
    setBusy(true);
    setError(null);
    try {
      await action();
    } catch (caught) {
      setError(describeError(caught, fallback));
    } finally {
      setBusy(false);
    }
  }

  function checkFingerprint() {
    void attempt(async () => {
      setScan(await scanMachine(form.host.trim(), portNumber(form.port)));
    }, "Could not reach that machine.");
  }

  function trustAndAdd() {
    if (scan === null) return;
    void attempt(async () => {
      await addMachine({
        name: form.name.trim(),
        host: form.host.trim(),
        port: portNumber(form.port),
        user: form.user.trim(),
        runtime: form.runtime,
        hostKey: scan.hostKey,
      });
      showAddMachine(false);
    }, "Could not add the machine.");
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (busy || !isFormComplete(form)) return;
    if (scan === null) {
      checkFingerprint();
      return;
    }
    trustAndAdd();
  }

  return { form, change, access, scan, busy, error, submit };
}
