import { PersonAvatar } from "~/features/members/person-avatar";

export function ComputerOwner({ name, mine }: { name: string; mine: boolean }) {
  return (
    <span className="flex shrink-0 items-center gap-2 rounded-full border border-border/60 py-0.5 ps-1 pe-2.5 text-xs text-muted-foreground">
      <PersonAvatar name={name} className="size-4" />
      {mine ? "You" : name}
    </span>
  );
}
