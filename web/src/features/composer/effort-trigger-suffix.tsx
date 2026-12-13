export function EffortTriggerSuffix({ word }: { word: string }) {
  return (
    <span className="-ms-0.5 flex shrink-0 items-center gap-1.5 text-muted-foreground group-hover/model-trigger:text-foreground group-data-pressed/model-trigger:text-foreground group-data-popup-open/model-trigger:text-foreground">
      <span data-composer-control-label className="max-w-24 truncate">
        {word}
      </span>
    </span>
  );
}
