import { Dialog } from "@base-ui/react/dialog";

import type { Member } from "~/api/types";
import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogTitle } from "~/components/ui/dialog-title";
import { Spinner } from "~/components/ui/spinner";
import { LimitField } from "~/features/members/limit-field";
import { unitWord } from "~/features/harnesses/spend-format";
import { useMemberLimits } from "~/features/members/use-member-limits";

export function MemberLimitsForm({ member }: { member: Member }) {
  const limits = useMemberLimits(member);

  return (
    <form onSubmit={limits.submit}>
      <DialogHeader>
        <DialogTitle>Limits for {member.name}</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <div className="grid grid-cols-2 gap-3">
          {limits.harnesses.map((harness) => (
            <LimitField
              key={harness.id}
              label={`${harness.name} ${unitWord(harness.costUnit)} per month`}
              value={limits.spendValue(harness.id)}
              onChange={(value) => limits.changeSpend(harness.id, value)}
            />
          ))}
        </div>
        <p className="text-xs text-muted-foreground">
          Each harness has its own monthly limit. 0 means no limit.
        </p>
        <div className="flex gap-3">
          <LimitField
            label="Bots"
            value={limits.form.bots}
            onChange={(bots) => limits.change({ bots })}
          />
          <LimitField
            label="Computers"
            value={limits.form.computers}
            onChange={(computers) => limits.change({ computers })}
          />
        </div>
        <div className="flex gap-3">
          <LimitField
            label="CPUs"
            value={limits.form.cpus}
            onChange={(cpus) => limits.change({ cpus })}
          />
          <LimitField
            label="Memory (GB)"
            value={limits.form.memoryGb}
            onChange={(memoryGb) => limits.change({ memoryGb })}
          />
        </div>
        <LimitField
          label="Storage (GB)"
          value={limits.form.storageGb}
          onChange={(storageGb) => limits.change({ storageGb })}
        />
        <p className="text-xs text-muted-foreground">
          CPUs and memory count across all of their computers. Storage counts the saved home folders
          of all their bots.
        </p>
        {limits.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {limits.error}
          </p>
        ) : null}
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        <Button type="submit" disabled={limits.busy || !limits.complete}>
          {limits.busy ? <Spinner /> : null}
          Save
        </Button>
      </DialogFooter>
    </form>
  );
}
