import { Dialog } from "@base-ui/react/dialog";

import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { PageBody } from "~/features/pages/page-body";
import { PageNotFound } from "~/features/pages/page-not-found";
import { PageDownloadLink } from "~/features/pages/page-download-link";
import { PageOpenLink } from "~/features/pages/page-open-link";
import { pageSource, pageTitle } from "~/features/pages/page-source";
import { closePageDialog, usePageDialogStore, type ExpandedPage } from "~/state/page-dialog-store";

function ExpandedPageContent({ page }: { page: ExpandedPage }) {
  const source = pageSource(page.file);
  const title = pageTitle(page, source);
  return (
    <>
      <div className="flex h-12 shrink-0 items-center gap-1 border-b border-border/70 pr-12 pl-4">
        <DialogTitle className="min-w-0 flex-1 truncate text-sm">{title}</DialogTitle>
        {source === null ? null : (
          <>
            <PageDownloadLink sessionId={page.sessionId} source={source} />
            <PageOpenLink sessionId={page.sessionId} source={source} version={page.version} />
          </>
        )}
      </div>
      {source === null ? (
        <div className="p-4">
          <PageNotFound file={page.file} />
        </div>
      ) : (
        <PageBody
          sessionId={page.sessionId}
          source={source}
          title={title}
          version={page.version}
          className="min-h-0 flex-1 rounded-b-[calc(var(--radius-2xl)-1px)]"
        />
      )}
    </>
  );
}

export function PageDialog() {
  const page = usePageDialogStore((state) => state.page);
  return (
    <Dialog.Root
      open={page !== null}
      onOpenChange={(open) => {
        if (!open) closePageDialog();
      }}
    >
      <DialogPopup className="h-[calc(100dvh-4rem)] max-w-[min(72rem,calc(100vw-2rem))] overflow-hidden max-sm:h-[calc(100dvh-3rem)]">
        {page === null ? null : <ExpandedPageContent page={page} />}
      </DialogPopup>
    </Dialog.Root>
  );
}
