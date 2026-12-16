import { UserPlusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { PairingBox } from "~/features/devices/pairing-box";
import { MemberDevicesDialog } from "~/features/members/member-devices-dialog";
import { MemberLimitsDialog } from "~/features/members/member-limits-dialog";
import { MemberRow } from "~/features/members/member-row";
import { NameFieldRow } from "~/features/members/name-field-row";
import { RemoveMemberDialog } from "~/features/members/remove-member-dialog";
import { useMembersPage } from "~/features/members/use-members-page";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";

export function MembersPage() {
  const page = useMembersPage();

  return (
    <>
      <SettingsSection title="Workspace">
        <SettingsGroup label="Workspace">
          <NameFieldRow
            label="Workspace name"
            value={page.workspaceName}
            placeholder="miko"
            onSave={page.renameWorkspace}
          />
        </SettingsGroup>
      </SettingsSection>
      <SettingsSection
        title="Members"
        action={
          <Button size="sm" variant="outline" disabled={page.busy} onClick={page.invite}>
            <UserPlusIcon />
            Invite
          </Button>
        }
      >
        <p className="text-sm text-muted-foreground">
          Everyone here has their own bots, connections and computers. Machines and Kiro accounts
          are shared.
        </p>
        {page.link ? (
          <PairingBox
            pairing={page.link.pairing}
            message={page.link.message}
            onClose={page.hideLink}
          />
        ) : null}
        <SettingsGroup label="Members">
          {page.members.map((member) => (
            <MemberRow
              key={member.id}
              member={member}
              busy={page.busy}
              onSignInLink={() => page.signInLink(member)}
            />
          ))}
        </SettingsGroup>
        {page.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {page.error}
          </p>
        ) : null}
      </SettingsSection>
      <MemberLimitsDialog />
      <MemberDevicesDialog />
      <RemoveMemberDialog />
    </>
  );
}
