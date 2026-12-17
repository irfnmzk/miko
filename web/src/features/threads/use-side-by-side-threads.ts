import { useMediaQuery } from "~/lib/use-media-query";

export const sideBySideQuery = "(min-width: 1100px)";

export function useSideBySideThreads(): boolean {
  return useMediaQuery(sideBySideQuery);
}
