import { Maximize2Icon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { PageBody } from "~/features/pages/page-body";
import type { PageDirective } from "~/features/pages/page-directives";
import { PageNotFound } from "~/features/pages/page-not-found";
import { PageOpenLink } from "~/features/pages/page-open-link";
import { pageSource, pageTitle } from "~/features/pages/page-source";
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
      className="overflow-hidden rounded-lg border border-border bg-card"
      data-page-card=""
    >
      <figcaption className="flex h-9 items-center gap-1 border-b border-border/70 pr-1.5 pl-3">
        <span className="min-w-0 flex-1 truncate text-xs font-medium text-foreground">{title}</span>
        <Button
          variant="ghost-muted"
          size="xs"
          onClick={() => openPageDialog({ sessionId, file: page.file, title: page.title, version })}
        >
          <Maximize2Icon />
          Expand
        </Button>
        <PageOpenLink sessionId={sessionId} source={source} version={version} />
      </figcaption>
      <PageBody
        sessionId={sessionId}
        source={source}
        title={title}
        version={version}
        className="h-[480px]"
      />
    </figure>
  );
}
