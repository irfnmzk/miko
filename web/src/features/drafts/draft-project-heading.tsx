import type { ReactNode } from "react";

import { useFitsInline } from "~/features/drafts/use-fits-inline";

const buildIn = "What should we build in";
const buildInSuffix = "?";

export function DraftProjectHeading({
  children,
  projectName,
}: {
  children: ReactNode;
  projectName: string;
}) {
  const { containerRef, inlineRef, fitsInline } = useFitsInline();

  return (
    <div ref={containerRef} className="group/draft-hero relative w-full" data-inline={fitsInline}>
      <span
        aria-hidden="true"
        className="pointer-events-none invisible absolute inset-x-0 top-0 h-0 overflow-hidden"
      >
        <span
          ref={inlineRef}
          className="flex w-max items-baseline gap-2 whitespace-nowrap font-normal text-3xl tracking-tight"
        >
          <span>{buildIn}</span>
          <span>
            <span className="font-medium">{projectName}</span>
            {buildInSuffix}
          </span>
        </span>
      </span>
      <h1 className="flex w-full flex-col items-center justify-center gap-2 text-center font-normal text-2xl text-foreground tracking-tight sm:text-3xl lg:group-data-[inline=true]/draft-hero:flex-row">
        <span className="max-w-full lg:group-data-[inline=true]/draft-hero:shrink-0 [@media(max-height:28rem)]:sr-only">
          <span className="lg:group-data-[inline=true]/draft-hero:hidden">
            What should we build?
          </span>
          <span className="hidden lg:group-data-[inline=true]/draft-hero:inline">{buildIn}</span>
        </span>
        <span className="flex min-w-0 max-w-full items-baseline justify-center text-base tracking-normal lg:group-data-[inline=true]/draft-hero:text-3xl lg:group-data-[inline=true]/draft-hero:tracking-tight">
          <span className="min-w-0">{children}</span>
          <span className="hidden shrink-0 whitespace-pre lg:group-data-[inline=true]/draft-hero:inline [@media(max-height:28rem)]:hidden!">
            {buildInSuffix}
          </span>
        </span>
      </h1>
    </div>
  );
}
