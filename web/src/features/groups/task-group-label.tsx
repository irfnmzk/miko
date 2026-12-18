import type { Task } from "~/api/types";
import { GroupAvatars } from "~/features/groups/group-avatars";
import { useTaskGroup } from "~/features/groups/use-task-group";

export function TaskGroupLabel({ task }: { task: Task }) {
  const group = useTaskGroup(task);
  if (group === null) return null;

  return (
    <span className="ms-auto flex min-w-0 max-w-[50%] shrink items-center gap-1.5 ps-2">
      <GroupAvatars
        members={group.members}
        className="-space-x-1.5"
        avatarClassName="size-4 ring-1 ring-background"
      />
      <span className="min-w-0 truncate" dir="auto">
        {group.name}
      </span>
    </span>
  );
}
