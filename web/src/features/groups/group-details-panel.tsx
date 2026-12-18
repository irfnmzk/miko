import { LogOutIcon } from "lucide-react";

import type { Bot, Group } from "~/api/types";
import { Button } from "~/components/ui/button";
import { ResizeHandle } from "~/components/ui/resize-handle";
import { ScrollArea } from "~/components/ui/scroll-area";
import { DetailsPanelTopBar } from "~/features/bots/details-panel-top-bar";
import { DetailsSection } from "~/features/bots/details-section";
import { NeedsYouSection } from "~/features/needs-you/needs-you-section";
import { AddMemberMenu } from "~/features/groups/add-member-menu";
import { GroupMemberRow } from "~/features/groups/group-member-row";
import { GroupPersonRow } from "~/features/groups/group-person-row";
import { memberStatus } from "~/features/groups/member-status";
import { useGroupMembership } from "~/features/groups/use-group-membership";
import { useSidePanelMotion } from "~/features/panel/side-panel-context";
import { GroupTasksSection } from "~/features/tasks/group-tasks-section";
import { useRightPanelWidth } from "~/features/panel/use-right-panel-width";
import { mobileFullScreenPanelClassName } from "~/lib/mobile-panel";
import { resizableWidthProperty } from "~/lib/use-resizable-width";
import { cn } from "~/lib/utils";
import { openLeaveGroupDialog } from "~/state/group-dialogs-store";
import { useGroupsStore } from "~/state/groups-store";

const detailsPanelWidth = { storageKey: "miko.botDetailsWidth", defaultWidth: 380 };

export function GroupDetailsPanel({ group, members }: { group: Group; members: Bot[] }) {
  const panelWidth = useRightPanelWidth(detailsPanelWidth);
  const motion = useSidePanelMotion();
  const membership = useGroupMembership(group);
  const groups = useGroupsStore((state) => state.groups);

  return (
    <aside
      ref={panelWidth.observeRow}
      aria-label="Group details"
      className={cn(
        "relative flex h-full min-h-0 min-w-0 max-w-full shrink-0 flex-col self-stretch border-l border-border bg-background",
        mobileFullScreenPanelClassName,
        motion.className,
      )}
      onAnimationEnd={motion.onAnimationEnd}
      style={{
        [resizableWidthProperty]: `${panelWidth.width}px`,
        width: `var(${resizableWidthProperty})`,
      }}
      data-right-panel
    >
      <ResizeHandle
        className="max-md:hidden"
        handlers={panelWidth.handlers}
        label="Resize panel"
        aria-valuenow={panelWidth.width}
        aria-valuemin={panelWidth.minWidth}
        aria-valuemax={panelWidth.maxWidth}
      />
      <DetailsPanelTopBar />
      <ScrollArea scrollFade className="min-h-0 flex-1">
        <NeedsYouSection waiting={group.waiting} botId={null} showGroup={false} />
        <GroupTasksSection group={group} members={members} />
        <DetailsSection title="People" meta={membership.people.length}>
          <ul className="flex flex-col gap-0.5">
            {membership.people.map((person) => (
              <GroupPersonRow
                key={person.id}
                person={person}
                canRemove={membership.canRemovePerson(person.id)}
                onRemove={() => membership.removePerson(person.id)}
              />
            ))}
          </ul>
        </DetailsSection>
        <DetailsSection title="Bots" meta={members.length}>
          <ul className="flex flex-col gap-0.5">
            {members.map((member) => (
              <GroupMemberRow
                key={member.id}
                bot={member}
                status={memberStatus(member, group, groups)}
                ownerLabel={membership.ownerLabel(member)}
                canRemove={membership.canRemoveBot(member)}
                onRemove={() => membership.removeBot(member.id)}
              />
            ))}
          </ul>
          {membership.canAdd ? (
            <AddMemberMenu
              candidates={membership.candidates}
              withPeople={membership.canAddPeople}
              onAdd={membership.add}
            />
          ) : null}
          {membership.error ? (
            <p role="alert" className="text-xs text-destructive-foreground">
              {membership.error}
            </p>
          ) : null}
        </DetailsSection>
        {membership.canLeave ? (
          <div className="border-t border-border/60 px-4 py-4">
            <Button size="sm" variant="outline" onClick={() => openLeaveGroupDialog(group)}>
              <LogOutIcon />
              Leave group
            </Button>
          </div>
        ) : null}
      </ScrollArea>
    </aside>
  );
}
