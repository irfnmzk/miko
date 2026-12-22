import { type FormEvent, useState } from "react";

import { describeError, setMemberLimits } from "~/api/client";
import type { Member, MemberLimits } from "~/api/types";
import { useHarnessCatalogs } from "~/features/composer/use-harness-catalogs";
import {
  type LimitsForm,
  limitsFormOf,
  limitsRequest,
  spendField,
} from "~/features/members/limits-form";
import { showMemberLimits } from "~/state/member-dialogs-store";
import { refreshMembers } from "~/state/sync";

const noLimits: MemberLimits = {
  spend: {},
  bots: 0,
  cpus: 0,
  memoryMb: 0,
  computers: 0,
  storageMb: 0,
  unlimited: false,
  spendResets: "",
};

export function useMemberLimits(member: Member) {
  const harnesses = useHarnessCatalogs();
  const [form, setForm] = useState<LimitsForm>(limitsFormOf(member.limits ?? noLimits));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const request = limitsRequest(form);

  async function save() {
    if (request === null) return;
    setBusy(true);
    setError(null);
    try {
      await setMemberLimits(member.id, request);
      await refreshMembers();
      showMemberLimits(null);
    } catch (caught) {
      setError(describeError(caught, "Could not save the limits."));
    } finally {
      setBusy(false);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (!busy && request !== null) void save();
  }

  function changeSpend(harnessId: string, value: string) {
    setForm((previous) => ({ ...previous, spend: { ...previous.spend, [harnessId]: value } }));
  }

  return {
    form,
    harnesses,
    spendValue: (harnessId: string) => spendField(form, harnessId),
    changeSpend,
    change: (next: Partial<LimitsForm>) => setForm((previous) => ({ ...previous, ...next })),
    busy,
    error,
    complete: request !== null,
    submit,
  };
}
