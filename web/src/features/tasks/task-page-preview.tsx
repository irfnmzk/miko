import { PageBody } from "~/features/pages/page-body";
import { pageSource, pageTitle } from "~/features/pages/page-source";
import type { TaskPreview } from "~/features/tasks/task-previews";
import { openPageDialog } from "~/state/page-dialog-store";

export function TaskPagePreview({ preview, version }: { preview: TaskPreview; version: string }) {
  const source = pageSource(preview.page.file);
  if (source === null) return null;
  const title = pageTitle(preview.page, source);

  return (
    <div className="relative z-10 mb-2 ml-[11px] w-fit pl-3.5">
      <span
        aria-hidden
        className="absolute -top-1.5 left-0 h-[calc(50%+0.375rem)] w-2.5 rounded-bl-md border-b border-l border-muted-foreground/40"
      />
      <button
        type="button"
        onClick={() =>
          openPageDialog({
            sessionId: preview.sessionId,
            file: preview.page.file,
            title: preview.page.title,
            version,
          })
        }
        aria-label={`Open ${title}`}
        title={title}
        className="relative block h-28 w-44 cursor-pointer overflow-hidden rounded-lg border border-border bg-background outline-none hover:border-ring/60 focus-visible:ring-2 focus-visible:ring-ring"
      >
        <span
          aria-hidden
          className="pointer-events-none absolute top-0 left-0 origin-top-left scale-25"
        >
          <PageBody
            sessionId={preview.sessionId}
            source={source}
            title={title}
            version={version}
            className="h-[448px] w-[704px]"
          />
        </span>
      </button>
    </div>
  );
}
