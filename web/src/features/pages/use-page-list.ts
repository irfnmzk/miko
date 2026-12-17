import { useState } from "react";

import type { ListedPage } from "~/features/pages/collect-pages";
import { matchingPages } from "~/features/pages/page-list";
import { useScreens } from "~/lib/use-screens";

export function usePageList(pages: readonly ListedPage[], origins: ReadonlyMap<string, string>) {
  const [query, setQuery] = useState("");
  const matching = matchingPages(pages, origins, query);
  const screens = useScreens(matching);

  return {
    query,
    search: (next: string) => {
      setQuery(next);
      screens.reset();
    },
    matchingCount: matching.length,
    ...screens,
  };
}
