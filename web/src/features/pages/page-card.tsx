import { Maximize2Icon } from "lucide-react";

import { botBubbleClassName } from "~/features/chat/bot-bubble-classes";
import { PageBody } from "~/features/pages/page-body";
import type { PageDirective } from "~/features/pages/page-directives";
import { PageNotFound } from "~/features/pages/page-not-found";
import { pageSource, pageTitle } from "~/features/pages/page-source";
import { cn } from "~/lib/utils";
import { openPageDialog } from "~/state/page-dialog-store";

export function PageCard({
  sessionId,
  page,
  version,
}: {
  sessionId: string;
  page: PageDirective;
  version: string;
}) {
  const source = pageSource(page.file);
  if (source === null) return <PageNotFound file={page.file} />;
  const title = pageTitle(page, source);

  return (
    <figure
      aria-label={title}
      className={cn(botBubbleClassName, "flex w-full flex-col gap-1.5 p-1.5")}
      data-page-card=""
    >
      <div className="overflow-hidden rounded-xl border border-border/60">
        <PageBody
          sessionId={sessionId}
          source={source}
          title={title}
          version={version}
          className="h-[min(420px,60dvh)]"
        />
      </div>
      <figcaption className="flex min-w-0 items-center gap-2 ps-2 pe-0.5 pb-0.5">
        <span className="min-w-0 flex-1 truncate text-[15px] font-medium text-foreground">
          {title}
        </span>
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
