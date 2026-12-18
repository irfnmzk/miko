import type { Bot, Group } from "~/api/types";
import { DetailsSection } from "~/features/bots/details-section";
import { ShowAllButton } from "~/features/lists/show-all-button";
import { AllTasksDialog } from "~/features/tasks/all-tasks-dialog";
import { GroupTaskRow } from "~/features/tasks/group-task-row";
import { NewGroupTaskField } from "~/features/tasks/new-group-task-field";
import { useGroupTasksSection } from "~/features/tasks/use-group-tasks-section";

export function GroupTasksSection({ group, members }: { group: Group; members: readonly Bot[] }) {
  const section = useGroupTasksSection(group.id);

  return (
    <DetailsSection title="Tasks" meta={section.openCount === 0 ? undefined : section.openCount}>
      <ul className="-mx-2 flex flex-col">
        {section.shown.map((task) => (
          <GroupTaskRow key={task.id} task={task} members={members} />
        ))}
        {section.hiddenCount > 0 ? (
          <ShowAllButton onClick={() => section.setListOpen(true)} />
        ) : null}
      </ul>
      <NewGroupTaskField groupId={group.id} />
      <AllTasksDialog
        open={section.listOpen}
        onOpenChange={section.setListOpen}
        tasks={section.tasks}
      />
    </DetailsSection>
  );
}
