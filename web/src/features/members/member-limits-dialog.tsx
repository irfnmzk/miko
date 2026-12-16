import { Dialog } from "@base-ui/react/dialog";

import { DialogPopup } from "~/components/ui/dialog-popup";
import { MemberLimitsForm } from "~/features/members/member-limits-form";
import { showMemberLimits, useMemberDialogsStore } from "~/state/member-dialogs-store";

export function MemberLimitsDialog() {
  const member = useMemberDialogsStore((state) => state.limitsFor);
  return (
    <Dialog.Root
      open={member !== null}
      onOpenChange={(next) => {
        if (!next) showMemberLimits(null);
      }}
    >
      <DialogPopup className="max-w-md">
        {member ? <MemberLimitsForm key={member.id} member={member} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
