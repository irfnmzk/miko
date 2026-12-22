import { ClaudeIcon } from "~/components/icons/claude-icon";
import { KiroIcon } from "~/components/icons/kiro-icon";
import { MikoLogo } from "~/components/icons/miko-logo";
import { ModelLogo } from "~/components/icons/model-logo";
import { cn } from "~/lib/utils";

export function ProviderIcon({
  harnessId,
  logo = "",
  className,
  iconClassName,
}: {
  harnessId: string;
  logo?: string;
  className?: string;
  iconClassName?: string;
}) {
  const ownIcon = harnessId === "kiro" || (harnessId === "claude" && logo === "");
  return (
    <span
      className={cn(
        "relative isolate z-30 inline-flex shrink-0 items-center justify-center overflow-visible",
        className,
      )}
    >
      {harnessId === "kiro" ? (
        <KiroIcon className={cn("size-5 shrink-0", iconClassName)} aria-hidden />
      ) : null}
      {harnessId === "claude" && logo === "" ? (
        <ClaudeIcon className={cn("size-5 shrink-0", iconClassName)} aria-hidden />
      ) : null}
      {!ownIcon && logo !== "" ? (
        <ModelLogo logo={logo} name="" className={cn("size-5", iconClassName)} />
      ) : null}
      {!ownIcon && logo === "" ? <MikoLogo className={cn("size-5", iconClassName)} /> : null}
    </span>
  );
}
