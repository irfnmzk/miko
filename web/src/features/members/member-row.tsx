import { CircleUserIcon } from "lucide-react";

import type { Member } from "~/api/types";
import { MemberRoleOwner } from "~/api/types";
import { useHarnessCatalogs } from "~/features/composer/use-harness-catalogs";
import { MemberRowMenu } from "~/features/members/member-row-menu";
import { memberUsageText, memberTitle } from "~/features/members/member-row-text";
import {
  showMemberDevices,
  showMemberLimits,
  showRemoveMember,
} from "~/state/member-dialogs-store";

export function MemberRow({
  member,
  busy,
  onSignInLink,
}: {
  member: Member;
  busy: boolean;
  onSignInLink: () => void;
}) {
  const owner = member.role === MemberRoleOwner;
  const harnesses = useHarnessCatalogs();

  return (
    <li className="flex min-w-0 items-center gap-3 px-4 py-3">
      <CircleUserIcon aria-hidden className="size-5 shrink-0 text-muted-foreground" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm font-medium text-foreground">{memberTitle(member)}</span>
        <span className="truncate text-xs text-muted-foreground">
          {memberUsageText(member, harnesses)}
        </span>
      </span>
      <MemberRowMenu
        name={member.name}
        busy={busy}
        onSignInLink={onSignInLink}
        onLimits={owner ? null : () => showMemberLimits(member)}
        onDevices={() => showMemberDevices(member)}
        onRemove={owner ? null : () => showRemoveMember(member)}
      />
    </li>
  );
}
