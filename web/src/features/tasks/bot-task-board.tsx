import type { Bot } from "~/api/types";
import { DetailsPlaceholder } from "~/features/bots/details-placeholder";
import { AllTasksDialog } from "~/features/tasks/all-tasks-dialog";
import { DoneTasksButton } from "~/features/tasks/done-tasks-button";
import { NewTaskButton } from "~/features/tasks/new-task-button";
import { TaskGroupList } from "~/features/tasks/task-group-list";
import { useBotTaskBoard } from "~/features/tasks/use-bot-task-board";

export function BotTaskBoard({ bot }: { bot: Bot }) {
  const board = useBotTaskBoard(bot);

  return (
    <div className="flex flex-col gap-4 px-2 pt-1 pb-4">
      <div className="px-2">
        <NewTaskButton onClick={board.newTask} />
      </div>
      {board.tasks.length === 0 ? (
        <div className="px-2">
          <DetailsPlaceholder>{`No tasks yet. Ask ${bot.name} to take something on.`}</DetailsPlaceholder>
        </div>
      ) : null}
      {board.groups.map((group) => (
        <TaskGroupList key={group.key} group={group} />
      ))}
      {board.tasks.length === 0 ? null : (
        <DoneTasksButton count={board.doneCount} onClick={() => board.setListOpen(true)} />
      )}
      <AllTasksDialog open={board.listOpen} onOpenChange={board.setListOpen} tasks={board.tasks} />
    </div>
  );
}
