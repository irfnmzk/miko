import { Spinner } from "~/components/ui/spinner";

export function FileLoadingState() {
  return (
    <div
      role="status"
      aria-label="Loading file"
      className="flex min-h-0 flex-1 items-center justify-center text-muted-foreground"
    >
      <Spinner size="lg" />
    </div>
  );
}
