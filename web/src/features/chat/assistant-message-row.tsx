export function AssistantMessageRow({ text, streaming }: { text: string; streaming: boolean }) {
  return (
    <div className="relative min-w-0 px-1 py-0.5">
      <h3 className="sr-only select-none">Assistant</h3>
      <div
        dir="auto"
        className="chat-markdown w-full min-w-0 text-sm leading-relaxed whitespace-pre-wrap text-foreground/[calc(90%+var(--appearance-contrast-boost)/10)] [overflow-wrap:anywhere] [word-break:break-word]"
        data-streaming={streaming ? "" : undefined}
      >
        {text}
      </div>
    </div>
  );
}
