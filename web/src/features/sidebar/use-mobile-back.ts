import { useParams, useSearch } from "@tanstack/react-router";

import { mobileBackBotId } from "~/features/threads/thread-search";

export function useMobileBackBotId(): string | null {
  const params = useParams({ strict: false });
  const search = useSearch({ strict: false });
  return mobileBackBotId(params, search);
}
