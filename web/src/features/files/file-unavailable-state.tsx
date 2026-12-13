export function FileUnavailableState() {
  return (
    <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-1 px-6 text-center">
      <p className="text-sm font-medium">No preview for this file</p>
      <p className="max-w-sm text-xs leading-relaxed text-muted-foreground">
        Binary files and files over 1 MB can't be shown or edited here.
      </p>
    </div>
  );
}
