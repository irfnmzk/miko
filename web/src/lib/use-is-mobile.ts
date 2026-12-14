import { useMediaQuery } from "~/lib/use-media-query";

export const mobileQuery = "(max-width: 767px)";

export function useIsMobile(): boolean {
  return useMediaQuery(mobileQuery);
}
