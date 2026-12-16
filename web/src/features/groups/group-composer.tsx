import type { Bot, Group, Item } from "~/api/types";
import { ComposerForm } from "~/features/chat/composer-form";
import { GroupActivity } from "~/features/groups/group-activity";
import { groupActivity } from "~/features/groups/group-members";
import { groupComposerPlaceholder } from "~/features/groups/group-composer-text";
import { useGroupComposer } from "~/features/groups/use-group-composer";

export function GroupComposer({
  group,
  members,
  items,
}: {
  group: Group;
  members: Bot[];
  items: Item[];
}) {
  const input = useGroupComposer(group, items);
  return (
    <div className="flex flex-col">
      <GroupActivity lines={groupActivity(group, members)} />
      <ComposerForm
        input={input}
        sessionId={null}
        placeholder={groupComposerPlaceholder(group.botIds.length)}
      />
    </div>
  );
}
