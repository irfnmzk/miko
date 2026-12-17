import type { Bot } from "~/api/types";
import { DetailsPlaceholder } from "~/features/bots/details-placeholder";
import { DetailsSection } from "~/features/bots/details-section";
import { ShowAllButton } from "~/features/lists/show-all-button";
import { AllTasksDialog } from "~/features/tasks/all-tasks-dialog";
import { TaskRow } from "~/features/tasks/task-row";
import { useBotTasksSection } from "~/features/tasks/use-bot-tasks-section";

export function BotTasksSection({ bot }: { bot: Bot }) {
  const section = useBotTasksSection(bot.id);

  return (
    <DetailsSection title="Tasks" meta={section.openCount === 0 ? undefined : section.openCount}>
      {section.tasks.length === 0 ? (
        <DetailsPlaceholder>{`No tasks yet. Ask ${bot.name} to take something on.`}</DetailsPlaceholder>
      ) : (
        <ul className="-mx-2 flex flex-col">
          {section.shown.length === 0 ? (
            <li className="px-2 py-1.5 text-sm text-muted-foreground">No open tasks.</li>
          ) : null}
          {section.shown.map((task) => (
            <TaskRow key={task.id} task={task} />
          ))}
          {section.hiddenCount > 0 ? (
            <ShowAllButton onClick={() => section.setListOpen(true)} />
          ) : null}
        </ul>
      )}
      <AllTasksDialog
        open={section.listOpen}
        onOpenChange={section.setListOpen}
        tasks={section.tasks}
      />
    </DetailsSection>
  );
}
