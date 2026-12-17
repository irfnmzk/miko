import { ChevronLeftIcon, ChevronRightIcon, SearchIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { LoadingState } from "~/components/ui/loading-state";
import { ModelSearchRow } from "~/features/harnesses/miko/model-search-row";
import type { useModelBrowser } from "~/features/harnesses/miko/use-model-browser";
import { SettingsGroup } from "~/features/settings/settings-section";

export function ModelSearch({ browser }: { browser: ReturnType<typeof useModelBrowser> }) {
  const page = browser.page;
  return (
    <div className="flex flex-col gap-2.5">
      <InputGroup>
        <SearchIcon aria-hidden className="ms-2.5 size-4 shrink-0 text-muted-foreground" />
        <InputGroupInput
          type="search"
          aria-label="Search models"
          placeholder="Search models"
          value={browser.query}
          onChange={(event) => browser.search(event.currentTarget.value)}
        />
      </InputGroup>
      {browser.loading ? <LoadingState label="Loading models" /> : null}
      {!browser.loading && page.models.length === 0 ? (
        <p className="text-sm text-muted-foreground">No models match.</p>
      ) : null}
      {page.models.length > 0 ? (
        <SettingsGroup label="Models">
          {page.models.map((model) => (
            <ModelSearchRow
              key={model.selectionId}
              model={model}
              busy={browser.busyId === model.selectionId}
              onAdd={() => browser.add(model)}
            />
          ))}
        </SettingsGroup>
      ) : null}
      {page.pageCount > 1 ? (
        <div className="flex items-center justify-between gap-3">
          <span className="text-xs text-muted-foreground tabular-nums">{page.label}</span>
          <div className="flex gap-1">
            <Button
              size="icon-sm"
              variant="outline"
              aria-label="Previous page"
              disabled={page.page <= 1}
              onClick={browser.previous}
            >
              <ChevronLeftIcon />
            </Button>
            <Button
              size="icon-sm"
              variant="outline"
              aria-label="Next page"
              disabled={page.page >= page.pageCount}
              onClick={browser.next}
            >
              <ChevronRightIcon />
            </Button>
          </div>
        </div>
      ) : null}
      {browser.error ? (
        <p role="alert" className="text-sm text-destructive-foreground">
          {browser.error}
        </p>
      ) : null}
    </div>
  );
}
