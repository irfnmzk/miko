import { GroupPersonMenu } from "~/features/groups/group-person-menu";
import { type GroupPerson, personNote } from "~/features/groups/group-permissions";
import { PersonAvatar } from "~/features/members/person-avatar";

export function GroupPersonRow({
  person,
  canRemove,
  onRemove,
}: {
  person: GroupPerson;
  canRemove: boolean;
  onRemove: () => void;
}) {
  const note = personNote(person);
  return (
    <li className="flex h-12 min-w-0 items-center gap-2.5">
      <PersonAvatar name={person.name} className="size-8 text-xs" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm text-foreground" dir="auto">
          {person.name}
        </span>
        {note === "" ? null : (
          <span className="truncate text-xs text-muted-foreground">{note}</span>
        )}
      </span>
      {canRemove ? <GroupPersonMenu name={person.name} onRemove={onRemove} /> : null}
    </li>
  );
}
