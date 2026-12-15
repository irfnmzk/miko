import { type FormEvent, useEffect, useState } from "react";

import { addComputer, computerAccess, describeError, scanComputer } from "~/api/client";
import type { ComputerAccess, ScanComputerResponse } from "~/api/types";
import { showAddComputer } from "~/state/settings-store";

export type Runtime = "docker" | "podman";

export interface ComputerForm {
  name: string;
  host: string;
  port: string;
  user: string;
  runtime: Runtime;
}

const emptyForm: ComputerForm = { name: "", host: "", port: "22", user: "", runtime: "docker" };

export function portNumber(port: string): number {
  const parsed = Number.parseInt(port.trim(), 10);
  return Number.isNaN(parsed) ? 0 : parsed;
}

export function isFormComplete(form: ComputerForm): boolean {
  return form.name.trim() !== "" && form.host.trim() !== "" && form.user.trim() !== "";
}

export function useAddComputer() {
  const [form, setForm] = useState<ComputerForm>(emptyForm);
  const [access, setAccess] = useState<ComputerAccess | null>(null);
  const [scan, setScan] = useState<ScanComputerResponse | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let current = true;
    computerAccess()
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

  function change(next: Partial<ComputerForm>) {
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
      setScan(await scanComputer(form.host.trim(), portNumber(form.port)));
    }, "Could not reach that computer.");
  }

  function trustAndAdd() {
    if (scan === null) return;
    void attempt(async () => {
      await addComputer({
        name: form.name.trim(),
        host: form.host.trim(),
        port: portNumber(form.port),
        user: form.user.trim(),
        runtime: form.runtime,
        hostKey: scan.hostKey,
      });
      showAddComputer(false);
    }, "Could not add the computer.");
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
