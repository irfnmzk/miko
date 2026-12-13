import type { FormEvent, KeyboardEvent, ReactNode } from "react";

import { ComposerHost } from "~/features/chat/composer-host";
import { ComposerShell } from "~/features/chat/composer-shell";
import { composerMainSurfaceClassName } from "~/features/chat/composer-surface-classes";
import { HarnessLabel } from "~/features/chat/harness-label";
import { SendButton } from "~/features/chat/send-button";

interface ComposerFormProps {
  text: string;
  onTextChange: (text: string) => void;
  onKeyDown: (event: KeyboardEvent<HTMLTextAreaElement>) => void;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
  canSend: boolean;
  sending: boolean;
  contextStrip?: ReactNode;
  primaryAction?: ReactNode;
}

export function ComposerForm({
  text,
  onTextChange,
  onKeyDown,
  onSubmit,
  canSend,
  sending,
  contextStrip,
  primaryAction,
}: ComposerFormProps) {
  return (
    <ComposerShell contextRow={contextStrip !== undefined}>
      <ComposerHost>
        <form className="relative z-10" onSubmit={onSubmit}>
          <div className={composerMainSurfaceClassName()} data-chat-composer-main-surface="true">
            <div
              className="rounded-2xl transition-[background-color] duration-200"
              data-chat-composer-surface="true"
            >
              <div className="relative px-4 pb-2 pt-3.5 sm:pt-4" data-chat-composer-body="true">
                <div className="relative grid grid-cols-[minmax(0,1fr)] font-(family-name:--font-composer,var(--font-sans)) text-(length:--font-size-prompt,var(--text-sm)) max-sm:pointer-coarse:text-(length:--font-size-prompt-touch)">
                  <textarea
                    autoFocus
                    dir="auto"
                    rows={2}
                    aria-label="Message"
                    placeholder="Ask anything"
                    value={text}
                    onChange={(event) => onTextChange(event.target.value)}
                    onKeyDown={onKeyDown}
                    className="-m-1 block field-sizing-content max-h-52 min-h-[round(up,calc(2lh+--spacing(2)),1px)] w-[calc(100%+--spacing(2))] resize-none overflow-y-auto bg-transparent p-1 leading-relaxed whitespace-pre-wrap wrap-break-word text-foreground placeholder:text-placeholder focus:outline-none"
                  />
                </div>
              </div>
              <div
                className="flex min-w-0 flex-nowrap items-center overflow-visible px-2 pb-2"
                data-chat-composer-footer="true"
              >
                <div className="relative flex min-w-0 flex-1 flex-nowrap items-center justify-end gap-2">
                  <div
                    className="relative flex min-w-0 flex-1 items-center justify-end gap-0.5"
                    data-chat-composer-footer-controls="true"
                  >
                    <HarnessLabel />
                  </div>
                  {primaryAction ?? <SendButton disabled={!canSend} sending={sending} />}
                </div>
              </div>
            </div>
          </div>
        </form>
      </ComposerHost>
      {contextStrip === undefined ? null : (
        <div className="min-h-0">
          <div className="relative z-0">
            <div className="pointer-events-auto">{contextStrip}</div>
          </div>
        </div>
      )}
    </ComposerShell>
  );
}
