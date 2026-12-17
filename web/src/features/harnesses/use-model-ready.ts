import { useHarnessCatalogs } from "~/features/composer/use-harness-catalogs";
import { useHarnessesStore } from "~/state/harnesses-store";

export function useModelReady(): { known: boolean; ready: boolean } {
  const catalogs = useHarnessCatalogs();
  const status = useHarnessesStore((state) => state.status);
  return {
    known: status === "loaded" || catalogs.length > 0,
    ready: catalogs.some((catalog) => catalog.available),
  };
}
