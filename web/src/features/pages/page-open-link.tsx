import { ExternalLinkIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { pageUrl, type PageSource } from "~/features/pages/page-source";
import { useAppearance } from "~/lib/use-appearance";

export function PageOpenLink({
  sessionId,
  source,
  version,
}: {
  sessionId: string;
  source: PageSource;
  version: string;
}) {
  const appearance = useAppearance();
  const theme = source.kind === "html" ? appearance : undefined;
  return (
    <Button
      variant="ghost-muted"
      size="icon-xs"
      aria-label="Open in new tab"
      title="Open in new tab"
      render={
        <a
          href={pageUrl(sessionId, source.path, { theme, version })}
          target="_blank"
          rel="noopener noreferrer"
        />
      }
    >
      <ExternalLinkIcon />
    </Button>
  );
}
