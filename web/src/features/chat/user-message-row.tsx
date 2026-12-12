export function UserMessageRow({ text }: { text: string }) {
  return (
    <div className="group @container flex flex-col items-end gap-1">
      <div
        className="relative min-w-0 max-w-[80%] rounded-2xl bg-message p-3 text-message-foreground"
        data-user-message-bubble=""
      >
        <h3 className="sr-only select-none">You</h3>
        <div dir="auto" className="relative" data-user-message-body="true">
          <div className="chat-markdown user-message-markdown w-full min-w-0 text-sm leading-relaxed whitespace-pre-wrap text-message-foreground [overflow-wrap:anywhere] [word-break:break-word]">
            {text}
          </div>
        </div>
      </div>
    </div>
  );
}
