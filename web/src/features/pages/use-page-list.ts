import { useState } from "react";

import type { BotPageView } from "~/features/pages/bot-page-view";
import { matchingPages } from "~/features/pages/page-list";
import { useScreens } from "~/lib/use-screens";

export function usePageList(views: readonly BotPageView[]) {
  const [query, setQuery] = useState("");
  const matching = matchingPages(views, query);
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
