import { ProviderIcon } from "~/components/icons/provider-icon";

export function HarnessLabel() {
  return (
    <span
      className="relative inline-flex h-7 min-w-0 shrink justify-between gap-1.5 rounded-(--control-radius) border border-transparent px-2 text-base font-medium whitespace-nowrap text-foreground/80 sm:text-sm [&_:is([data-chat-provider-model-picker-label])]:[text-box:trim-both_cap_alphabetic] supports-[text-box:trim-both_cap_alphabetic]:[&_:is([data-chat-provider-model-picker-label])]:py-1.5 [&_svg]:pointer-events-none [&_svg]:shrink-0"
      data-chat-provider-model-picker="true"
    >
      <span className="flex min-w-0 flex-1 items-center gap-1.5">
        <span data-chat-provider-model-picker-icon className="contents">
          <ProviderIcon className="size-4" iconClassName="size-4" />
        </span>
        <span
          className="min-w-0 max-w-56 flex-1 truncate overflow-hidden"
          data-chat-provider-model-picker-label="true"
        >
          Kiro
        </span>
      </span>
    </span>
  );
}
