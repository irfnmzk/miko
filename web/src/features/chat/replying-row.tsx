import { Spinner } from "~/components/ui/spinner";

export function ReplyingRow({ step, place }: { step: string; place: string }) {
  return (
    <div className="flex h-6 min-w-0 items-center gap-2 px-1 text-sm text-muted-foreground">
      <Spinner size="sm" className="shrink-0" />
      <span role="status">{place === "" ? "Working…" : `Working in ${place}…`}</span>
      {step === "" ? null : <span className="tabular-nums text-muted-foreground/80">· {step}</span>}
    </div>
  );
}
