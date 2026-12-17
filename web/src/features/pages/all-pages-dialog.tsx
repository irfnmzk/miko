import { Dialog } from "@base-ui/react/dialog";

import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { ListPager } from "~/features/lists/list-pager";
import { ListSearchField } from "~/features/lists/list-search-field";
import type { ListedPage } from "~/features/pages/collect-pages";
import { PageRow } from "~/features/pages/page-row";
import { usePageList } from "~/features/pages/use-page-list";

export function AllPagesDialog({
  open,
  onOpenChange,
  pages,
  origins,
  sessionId,
  onOpenPage,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  pages: ListedPage[];
  origins: Map<string, string>;
  sessionId: string;
  onOpenPage: (page: ListedPage) => void;
}) {
  const list = usePageList(pages, origins);

  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <DialogPopup className="max-w-lg">
        <DialogHeader>
          <DialogTitle>{`Pages · ${pages.length}`}</DialogTitle>
          <ListSearchField query={list.query} onQueryChange={list.search} label="Search pages" />
        </DialogHeader>
        <DialogPanel className="h-[min(60vh,40rem)]">
          {list.matchingCount === 0 ? (
            <p className="py-6 text-center text-sm text-muted-foreground">No pages match.</p>
          ) : (
            <ul className="-mx-2 flex flex-col">
              {list.shown.map((page) => (
                <PageRow
                  key={page.file}
                  page={page}
                  sessionId={sessionId}
                  origin={origins.get(page.file)}
                  onOpen={onOpenPage}
                />
              ))}
            </ul>
          )}
        </DialogPanel>
        <DialogFooter className="block">
          <ListPager
            range={list.range}
            hasPrevious={list.hasPrevious}
            hasNext={list.hasNext}
            onPrevious={list.previous}
            onNext={list.next}
          />
        </DialogFooter>
      </DialogPopup>
    </Dialog.Root>
  );
}
