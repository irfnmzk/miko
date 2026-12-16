import { type FormEvent, useState } from "react";

import { describeError, renameMe, renameWorkspace } from "~/api/client";
import type { Me } from "~/api/types";
import { asksForWorkspaceName, workspacePlaceholder } from "~/features/auth/onboarding-text";
import { replaceMe } from "~/state/me-store";

async function saveNames(name: string, workspaceName: string | null): Promise<Me> {
  const renamed = await renameMe(name);
  if (workspaceName === null) return renamed;
  return renameWorkspace(workspaceName);
}

export function useOnboardingForm(me: Me) {
  const askWorkspace = asksForWorkspaceName(me);
  const [name, setName] = useState("");
  const [workspaceName, setWorkspaceName] = useState("");
  const [saving, setSaving] = useState(false);
  const [problem, setProblem] = useState("");
  const complete = name.trim() !== "" && (!askWorkspace || workspaceName.trim() !== "");

  async function save() {
    setSaving(true);
    setProblem("");
    try {
      replaceMe(await saveNames(name.trim(), askWorkspace ? workspaceName.trim() : null));
    } catch (error) {
      setProblem(describeError(error, "miko could not save your name."));
      setSaving(false);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (complete && !saving) void save();
  }

  return {
    askWorkspace,
    name,
    setName,
    workspaceName,
    setWorkspaceName,
    workspacePlaceholder: workspacePlaceholder(name),
    saving,
    problem,
    complete,
    submit,
  };
}
