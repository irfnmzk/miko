import { Link } from "@tanstack/react-router";
import { UsersIcon } from "lucide-react";

import type { Item } from "~/api/types";

export function OriginRow({ item }: { item: Item }) {
  const origin = item.origin;
  return (
    <div className="flex min-w-0 items-center gap-1.5 border-t border-border/60 pt-3 text-xs text-muted-foreground">
      <UsersIcon aria-hidden className="size-3.5 shrink-0" />
      <span className="shrink-0">In</span>
      {origin ? (
        <Link
          to="/groups/$groupId"
          params={{ groupId: origin.groupId }}
          className="shrink-0 font-medium text-foreground hover:underline"
        >
          {origin.groupName}
        </Link>
      ) : (
        <span className="shrink-0">a group</span>
      )}
      <span className="min-w-0 truncate" dir="auto">
        {item.text}
      </span>
    </div>
  );
}
