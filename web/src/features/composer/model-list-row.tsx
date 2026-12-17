import { CheckIcon, EyeIcon } from "lucide-react";
import { memo } from "react";

import { ProviderIcon } from "~/components/icons/provider-icon";
import { ComboboxItem } from "~/components/ui/combobox-item";
import type { ModelPickerItem } from "~/features/composer/model-picker-items";

export const ModelListRow = memo(function ModelListRow({
  item,
  index,
  isSelected,
}: {
  item: ModelPickerItem;
  index: number;
  isSelected: boolean;
}) {
  return (
    <ComboboxItem
      selectedFill={false}
      index={index}
      value={item.key}
      className="group relative w-full !min-w-0 max-w-full cursor-pointer"
    >
      <ProviderIcon
        harnessId={item.harnessId}
        logo={item.logo}
        className="size-4"
        iconClassName="size-4"
      />
      <div className="flex min-w-0 flex-1 items-center gap-2 text-left">
        <div
          className="min-w-0 truncate text-sm font-normal leading-snug"
          onPointerEnter={(event) => {
            const name = event.currentTarget;
            name.title = name.scrollWidth > name.clientWidth ? item.name : "";
          }}
        >
          {item.name}
          <span className="sr-only">, {item.harnessName}</span>
        </div>
        {item.images ? (
          <EyeIcon
            className="size-3.5 shrink-0 text-muted-foreground"
            aria-label="Can see images"
          />
        ) : null}
        {isSelected ? <CheckIcon className="size-3.5 shrink-0" aria-hidden="true" /> : null}
      </div>
      {item.starred ? null : <span className="shrink-0 text-xs text-muted-foreground">Add</span>}
      {item.creditMultiplier ? (
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
          {item.creditMultiplier}
          <span className="sr-only"> credits</span>
        </span>
      ) : null}
    </ComboboxItem>
  );
});
