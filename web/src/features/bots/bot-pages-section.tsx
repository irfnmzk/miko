import { FileImageIcon, FileTextIcon, PanelsTopLeftIcon } from "lucide-react";
import { useMemo } from "react";

import type { Bot } from "~/api/types";
import { DetailsPlaceholder } from "~/features/bots/details-placeholder";
import { DetailsSection } from "~/features/bots/details-section";
import { collectPages, type ListedPage } from "~/features/pages/collect-pages";
import { pageSource, pageTitle, type PageKind } from "~/features/pages/page-source";
import { pageVersion } from "~/features/pages/page-version";
import { openPageDialog } from "~/state/page-dialog-store";
import { useSessionsStore } from "~/state/sessions-store";

const noItems: never[] = [];

const kindIcons: Record<PageKind, typeof FileTextIcon> = {
  html: PanelsTopLeftIcon,
  image: FileImageIcon,
  markdown: FileTextIcon,
};

function PageRow({ page, onOpen }: { page: ListedPage; onOpen: () => void }) {
  const source = pageSource(page.file);
  const Icon = source === null ? FileTextIcon : kindIcons[source.kind];
  return (
    <li>
      <button
        type="button"
        onClick={onOpen}
        className="flex w-full min-w-0 items-center gap-2 rounded-md px-2 py-1.5 text-left text-xs text-foreground hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        <Icon className="size-3.5 shrink-0 text-muted-foreground" />
        <span className="min-w-0 flex-1 truncate">{pageTitle(page, source)}</span>
        <span className="max-w-[45%] shrink-0 truncate font-mono text-2xs text-muted-foreground">
          {page.file}
        </span>
      </button>
    </li>
  );
}

export function BotPagesSection({ bot }: { bot: Bot }) {
  const items = useSessionsStore((state) => state.itemsBySession[bot.sessionId]) ?? noItems;
  const pages = useMemo(() => collectPages(items), [items]);
  const version = pageVersion(items, false);

  return (
    <DetailsSection title="Pages" meta={pages.length === 0 ? undefined : pages.length}>
      {pages.length === 0 ? (
        <DetailsPlaceholder>{`No pages yet. Ask ${bot.name} for a chart or a report.`}</DetailsPlaceholder>
      ) : (
        <ul className="-mx-2 flex flex-col">
          {pages.map((page) => (
            <PageRow
              key={page.file}
              page={page}
              onOpen={() =>
                openPageDialog({
                  sessionId: bot.sessionId,
                  file: page.file,
                  title: page.title,
                  version,
                })
              }
            />
          ))}
        </ul>
      )}
    </DetailsSection>
  );
}
