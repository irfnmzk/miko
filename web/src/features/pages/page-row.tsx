import { FileTextIcon } from "lucide-react";
import { memo } from "react";

import type { ListedPage } from "~/features/pages/collect-pages";
import { pageKindIcons } from "~/features/pages/page-kind-icon";
import { listedPageTitle } from "~/features/pages/page-origin";
import { PageRowMenu } from "~/features/pages/page-row-menu";
import { pageSource, pageUrl } from "~/features/pages/page-source";
import { chatTime } from "~/lib/chat-time";

function PageRowBody({
  page,
  sessionId,
  origin,
  onOpen,
}: {
  page: ListedPage;
  sessionId: string;
  origin: string | undefined;
  onOpen: (page: ListedPage) => void;
}) {
  const source = pageSource(page.file);
  const Icon = source === null ? FileTextIcon : pageKindIcons[source.kind];
  const title = listedPageTitle(page);

  return (
    <li className="flex min-w-0 items-center gap-1 rounded-md pr-1 hover:bg-accent">
      <button
        type="button"
        onClick={() => onOpen(page)}
        className="flex min-w-0 flex-1 cursor-pointer items-center gap-2 rounded-md py-1.5 pl-2 text-left outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        <Icon aria-hidden className="size-3.5 shrink-0 text-muted-foreground" />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm text-foreground" dir="auto">
            {title}
          </span>
          {origin === undefined ? null : (
            <span className="truncate text-xs text-muted-foreground" dir="auto">
              {`from ${origin}`}
            </span>
          )}
        </span>
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
          {chatTime(page.updatedAt)}
        </span>
      </button>
      <PageRowMenu
        title={title}
        downloadUrl={source === null ? null : pageUrl(sessionId, source.path)}
        downloadName={source?.name ?? title}
        onOpen={() => onOpen(page)}
        onCopyPath={() => void navigator.clipboard.writeText(page.file)}
      />
    </li>
  );
}

export const PageRow = memo(PageRowBody);
