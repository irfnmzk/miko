import { ChevronRightIcon } from "lucide-react";

import { fileBreadcrumbs } from "~/features/files/file-breadcrumb-path";
import { cn } from "~/lib/utils";

export function FileBreadcrumbs({ rootLabel, path }: { rootLabel: string; path: string }) {
  const breadcrumbs = fileBreadcrumbs(rootLabel, path);
  return (
    <nav aria-label="File path" className="flex h-full">
      <ol className="flex items-center">
        {breadcrumbs.map((crumb, index) => {
          const current = index === breadcrumbs.length - 1;
          return (
            <li
              key={crumb.path || "root"}
              className="flex min-w-0 shrink-0 items-center"
              data-file-crumb
              data-current-file-crumb={current}
            >
              <span
                aria-current={current ? "page" : undefined}
                title={crumb.path || rootLabel}
                className={cn(
                  "block max-w-40 truncate rounded-sm px-0.5",
                  current ? "font-medium text-foreground" : "text-muted-foreground",
                )}
              >
                {crumb.label}
              </span>
              {current ? null : (
                <ChevronRightIcon
                  aria-hidden
                  className="mx-1 size-3.5 shrink-0 text-muted-foreground/60"
                />
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
