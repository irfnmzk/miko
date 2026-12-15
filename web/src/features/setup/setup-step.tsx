import { CircleCheckIcon, CircleIcon } from "lucide-react";
import type { ReactNode } from "react";

export function SetupStep({
  done,
  title,
  children,
}: {
  done: boolean;
  title: string;
  children?: ReactNode;
}) {
  return (
    <li className="flex gap-3">
      {done ? (
        <CircleCheckIcon aria-label="Done" className="mt-0.5 size-5 shrink-0 text-success" />
      ) : (
        <CircleIcon aria-label="To do" className="mt-0.5 size-5 shrink-0 text-muted-foreground" />
      )}
      <div className="flex min-w-0 flex-1 flex-col gap-2">
        <span className="text-sm font-medium text-foreground">{title}</span>
        {children}
      </div>
    </li>
  );
}
