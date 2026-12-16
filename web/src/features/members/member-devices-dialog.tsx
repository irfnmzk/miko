import { Dialog } from "@base-ui/react/dialog";

import { DialogPopup } from "~/components/ui/dialog-popup";
import { MemberDevicesList } from "~/features/members/member-devices-list";
import { showMemberDevices, useMemberDialogsStore } from "~/state/member-dialogs-store";

export function MemberDevicesDialog() {
  const member = useMemberDialogsStore((state) => state.devicesFor);
  return (
    <Dialog.Root
      open={member !== null}
      onOpenChange={(next) => {
        if (!next) showMemberDevices(null);
      }}
    >
      <DialogPopup className="max-w-md">
        {member ? <MemberDevicesList key={member.id} member={member} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
