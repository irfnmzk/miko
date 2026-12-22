import { PlusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { ComputerGroupList } from "~/features/computers/computer-group-list";
import { groupComputers } from "~/features/computers/computer-groups";
import { useRegisterPC } from "~/features/computers/use-register-pc";
import { SettingsSection } from "~/features/settings/settings-section";
import { useBotsStore } from "~/state/bots-store";
import { showAddStandalone, showNewComputer } from "~/state/computer-dialogs-store";
import { useComputersStore } from "~/state/computers-store";
import { useHosting, useIsOwner, useMyId } from "~/state/me-store";
import { useMembersStore } from "~/state/members-store";
import { showAddMachine } from "~/state/settings-store";

export function ComputerList() {
  const machines = useComputersStore((state) => state.machines);
  const computers = useComputersStore((state) => state.computers);
  const bots = useBotsStore((state) => state.bots);
  const members = useMembersStore((state) => state.members);
  const myId = useMyId();
  const owner = useIsOwner();
  const standalone = useHosting().standaloneComputers;
  const thisPC = useRegisterPC();
  const groups = groupComputers(machines, computers, myId, members);

  return (
    <SettingsSection
      title="Computers"
      action={
        <div className="flex flex-wrap justify-end gap-2">
          {thisPC.allowed ? (
            <Button size="sm" variant="outline" disabled={thisPC.busy} onClick={thisPC.register}>
              Register this PC
            </Button>
          ) : null}
          {standalone ? (
            <Button size="sm" variant="outline" onClick={() => showAddStandalone(true)}>
              Add standalone
            </Button>
          ) : null}
          {owner ? (
            <Button size="sm" variant="outline" onClick={() => showAddMachine(true)}>
              Add machine
            </Button>
          ) : null}
          <Button
            size="sm"
            variant="outline"
            disabled={machines.length === 0}
            onClick={() => showNewComputer(true)}
          >
            <PlusIcon />
            New computer
          </Button>
        </div>
      }
    >
      <p className="text-sm text-muted-foreground">
        Where your bots work: containers on machines, standalone containers, or your own PC.
      </p>
      {thisPC.error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {thisPC.error}
        </p>
      ) : null}
      {groups.length === 0 ? (
        <p className="text-sm text-muted-foreground">No computers yet.</p>
      ) : (
        groups.map((group) => (
          <ComputerGroupList
            key={group.id}
            group={group}
            bots={bots}
            manageMachines={owner}
            showOwner={members.length > 1}
          />
        ))
      )}
    </SettingsSection>
  );
}
