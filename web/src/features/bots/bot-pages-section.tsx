import type { Bot } from "~/api/types";
import { DetailsPlaceholder } from "~/features/bots/details-placeholder";
import { DetailsSection } from "~/features/bots/details-section";
import { AllPagesDialog } from "~/features/pages/all-pages-dialog";
import { PageRow } from "~/features/pages/page-row";
import { ShowAllButton } from "~/features/lists/show-all-button";
import { useBotPages } from "~/features/pages/use-bot-pages";

export function BotPagesSection({ bot }: { bot: Bot }) {
  const pages = useBotPages(bot);

  return (
    <DetailsSection title="Pages" meta={pages.pages.length === 0 ? undefined : pages.pages.length}>
      {pages.pages.length === 0 ? (
        <DetailsPlaceholder>{`No pages yet. Ask ${bot.name} for a chart or a report.`}</DetailsPlaceholder>
      ) : (
        <ul className="-mx-2 flex flex-col">
          {pages.shown.map((page) => (
            <PageRow
              key={page.file}
              page={page}
              sessionId={bot.sessionId}
              origin={pages.origins.get(page.file)}
              onOpen={pages.open}
            />
          ))}
          {pages.hiddenCount > 0 ? <ShowAllButton onClick={() => pages.setListOpen(true)} /> : null}
        </ul>
      )}
      <AllPagesDialog
        open={pages.listOpen}
        onOpenChange={pages.setListOpen}
        pages={pages.pages}
        origins={pages.origins}
        sessionId={bot.sessionId}
        onOpenPage={pages.open}
      />
    </DetailsSection>
  );
}
