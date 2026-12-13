import { useState } from "react";

import { Spinner } from "~/components/ui/spinner";
import { ChatMarkdown } from "~/features/markdown/chat-markdown";
import { PageNotFound } from "~/features/pages/page-not-found";
import { pageUrl, type PageSource } from "~/features/pages/page-source";
import { usePageText } from "~/features/pages/use-page-text";
import { useAppearance } from "~/lib/use-appearance";
import { cn } from "~/lib/utils";

export function PageBody({
  sessionId,
  source,
  title,
  version,
  className,
}: {
  sessionId: string;
  source: PageSource;
  title: string;
  version: string;
  className: string;
}) {
  const appearance = useAppearance();
  const [brokenImage, setBrokenImage] = useState<string | null>(null);
  const themedUrl = pageUrl(sessionId, source.path, { theme: appearance, version });
  const plainUrl = pageUrl(sessionId, source.path, { version });
  const markdown = usePageText(plainUrl, source.kind === "markdown");

  if (source.kind === "html") {
    return (
      <iframe
        key={themedUrl}
        src={themedUrl}
        title={title}
        sandbox="allow-scripts"
        loading="lazy"
        referrerPolicy="no-referrer"
        className={cn("block w-full border-0 bg-background", className)}
      />
    );
  }

  if (source.kind === "image") {
    if (brokenImage === plainUrl) return <PageNotFound file={source.path} />;
    return (
      <div
        className={cn(
          "flex items-center justify-center overflow-auto bg-background p-3",
          className,
        )}
      >
        <img
          src={plainUrl}
          alt={title}
          loading="lazy"
          referrerPolicy="no-referrer"
          onError={() => setBrokenImage(plainUrl)}
          className="max-h-full max-w-full object-contain"
        />
      </div>
    );
  }

  if (markdown.failed) return <PageNotFound file={source.path} />;
  return (
    <div className={cn("overflow-auto bg-background px-4 py-3", className)}>
      {markdown.text === null ? (
        <div className="flex h-full items-center justify-center text-muted-foreground">
          <Spinner />
        </div>
      ) : (
        <div className="chat-markdown w-full min-w-0 text-sm leading-relaxed text-foreground [overflow-wrap:anywhere]">
          <ChatMarkdown text={markdown.text} />
        </div>
      )}
    </div>
  );
}
