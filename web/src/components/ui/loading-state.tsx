import { Spinner } from "~/components/ui/spinner";

export function LoadingState({ label }: { label: string }) {
  return (
    <div
      role="status"
      aria-label={label}
      className="flex min-h-0 flex-1 items-center justify-center bg-background"
    >
      <Spinner size="lg" tone="muted" />
    </div>
  );
}
