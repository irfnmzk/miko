import { DownloadIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { pageUrl, type PageSource } from "~/features/pages/page-source";

export function PageDownloadLink({ sessionId, source }: { sessionId: string; source: PageSource }) {
  return (
    <Button
      variant="ghost-muted"
      size="icon-xs"
      aria-label={`Download ${source.name}`}
      title="Download"
      render={<a href={pageUrl(sessionId, source.path)} download={source.name} />}
    >
      <DownloadIcon />
    </Button>
  );
}
