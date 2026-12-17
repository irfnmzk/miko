import { ChevronRightIcon } from "lucide-react";

import type { HarnessCatalog } from "~/api/types";
import { ProviderIcon } from "~/components/icons/provider-icon";
import { harnessRowLine } from "~/features/harnesses/harness-row-text";

export function HarnessRow({ catalog, onOpen }: { catalog: HarnessCatalog; onOpen: () => void }) {
  return (
    <li>
      <button
        type="button"
        onClick={onOpen}
        className="flex w-full min-w-0 cursor-pointer items-center gap-3 px-4 py-3 text-left outline-none hover:bg-accent focus-visible:bg-accent"
      >
        <ProviderIcon harnessId={catalog.id} className="size-6" iconClassName="size-6" />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm font-medium text-foreground">{catalog.name}</span>
          <span className="truncate text-xs text-muted-foreground">{harnessRowLine(catalog)}</span>
        </span>
        <ChevronRightIcon aria-hidden className="size-4 shrink-0 text-muted-foreground" />
      </button>
    </li>
  );
}
