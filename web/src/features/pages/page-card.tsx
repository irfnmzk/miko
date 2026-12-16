import { DownloadIcon, Maximize2Icon } from "lucide-react";

import { botBubbleClassName } from "~/features/chat/bot-bubble-classes";
import { PageBody } from "~/features/pages/page-body";
import type { PageDirective } from "~/features/pages/page-directives";
import { pageKindIcons } from "~/features/pages/page-kind-icon";
import { pageSource, pageTitle, pageUrl } from "~/features/pages/page-source";
import { PageNotFound } from "~/features/pages/page-not-found";
import { cn } from "~/lib/utils";
import { openPageDialog } from "~/state/page-dialog-store";

export function PageCard({
  sessionId,
  page,
  version,
  collapsed = false,
}: {
  sessionId: string;
  page: PageDirective;
  version: string;
  collapsed?: boolean;
}) {
  const source = pageSource(page.file);
  if (source === null) return <PageNotFound file={page.file} />;
  const title = pageTitle(page, source);
  const Icon = pageKindIcons[source.kind];

  return (
    <figure
      aria-label={title}
      className={cn(botBubbleClassName, "flex w-full flex-col gap-1.5 p-1.5")}
      data-page-card=""
    >
      {collapsed ? null : (
        <div className="overflow-hidden rounded-xl border border-border/60">
          <PageBody
            sessionId={sessionId}
            source={source}
            title={title}
            version={version}
            className="h-[min(420px,60dvh)]"
          />
        </div>
      )}
      <figcaption className="flex min-w-0 items-center gap-2 ps-2 pe-0.5 pb-0.5">
        {collapsed ? <Icon aria-hidden className="size-4 shrink-0 text-muted-foreground" /> : null}
        <span className="min-w-0 flex-1 truncate text-[15px] font-medium text-foreground">
          {collapsed ? `Page: ${title}` : title}
        </span>
        <a
          href={pageUrl(sessionId, source.path)}
          download={source.name}
          aria-label={`Download ${source.name}`}
          title="Download"
          className="inline-flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-full border border-border bg-background text-foreground outline-none transition-[background-color,scale] hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring active:scale-[0.97]"
        >
          <DownloadIcon aria-hidden className="size-3.5" />
        </a>
        <button
          type="button"
          onClick={() => openPageDialog({ sessionId, file: page.file, title: page.title, version })}
          className="inline-flex h-8 shrink-0 cursor-pointer items-center gap-1.5 rounded-full border border-border bg-background px-3 text-sm font-medium text-foreground outline-none transition-[background-color,scale] hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring active:scale-[0.97]"
        >
          <Maximize2Icon aria-hidden className="size-3.5" />
          Expand
        </button>
      </figcaption>
    </figure>
  );
}
