import { AntigravityIcon } from "~/components/icons/antigravity-icon";
import { ClaudeIcon } from "~/components/icons/claude-icon";
import { CodexIcon } from "~/components/icons/codex-icon";
import { KiroIcon } from "~/components/icons/kiro-icon";
import { MikoLogo } from "~/components/icons/miko-logo";
import { ModelLogo } from "~/components/icons/model-logo";
import { cn } from "~/lib/utils";

const cliHarnessIds = new Set(["claude", "codex", "antigravity"]);

function hasOwnIcon(harnessId: string, logo: string): boolean {
  return harnessId === "kiro" || (cliHarnessIds.has(harnessId) && logo === "");
}

function OwnIcon({ harnessId, className }: { harnessId: string; className: string }) {
  if (harnessId === "kiro") return <KiroIcon className={className} aria-hidden />;
  if (harnessId === "claude") return <ClaudeIcon className={className} aria-hidden />;
  if (harnessId === "codex") return <CodexIcon className={className} aria-hidden />;
  return <AntigravityIcon className={className} />;
}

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
  const ownIcon = hasOwnIcon(harnessId, logo);
  return (
    <span
      className={cn(
        "relative isolate z-30 inline-flex shrink-0 items-center justify-center overflow-visible",
        className,
      )}
    >
      {ownIcon ? (
        <OwnIcon harnessId={harnessId} className={cn("size-5 shrink-0", iconClassName)} />
      ) : null}
      {!ownIcon && logo !== "" ? (
        <ModelLogo logo={logo} name="" className={cn("size-5", iconClassName)} />
      ) : null}
      {!ownIcon && logo === "" ? <MikoLogo className={cn("size-5", iconClassName)} /> : null}
    </span>
  );
}
