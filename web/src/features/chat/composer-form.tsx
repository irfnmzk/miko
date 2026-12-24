import type { DragEvent, ReactNode } from "react";

import { backgroundDrawerPosition } from "~/features/chat/background-drawer-position";
import { ComposerHost } from "~/features/chat/composer-host";
import { ComposerShell } from "~/features/chat/composer-shell";
import { composerMainSurfaceClassName } from "~/features/chat/composer-surface-classes";
import { SendButton } from "~/features/chat/send-button";
import { ComposerAttachButton } from "~/features/composer/composer-attach-button";
import { ComposerAttachmentStrip } from "~/features/composer/composer-attachment-strip";
import { ComposerCommandMenu } from "~/features/composer/composer-command-menu";
import { ComposerPromptEditor } from "~/features/composer/composer-prompt-editor";
import { ProviderModelPicker } from "~/features/composer/provider-model-picker";
import { type ComposerInput, composerPlaceholder } from "~/features/composer/use-composer-input";
import type { ComposerModelPicker } from "~/features/composer/use-provider-model-picker";
import { cn } from "~/lib/utils";

interface ComposerFormProps {
  input: ComposerInput;
  sessionId: string | null;
  picker?: ComposerModelPicker;
  controls?: ReactNode;
  placeholder?: string;
  contextStrip?: ReactNode;
  primaryAction?: ReactNode;
  drawer?: ReactNode;
}

const commandListId = "composer-command-menu";

function draggedFiles(event: DragEvent): boolean {
  return Array.from(event.dataTransfer.types).includes("Files");
}

export function ComposerForm({
  input,
  sessionId,
  picker,
  controls,
  placeholder = composerPlaceholder,
  contextStrip,
  primaryAction,
  drawer,
}: ComposerFormProps) {
  const { menu } = input;

  return (
    <ComposerShell contextRow={contextStrip !== undefined}>
      {menu.trigger ? (
        <div
          className="pointer-events-auto absolute inset-x-(--chat-composer-drawer-inset) bottom-[calc(100%-1rem-1px)] z-0 flex flex-col"
          data-composer-drawer-layer="true"
        >
          <ComposerCommandMenu
            listId={commandListId}
            kind={menu.trigger.kind}
            items={menu.items}
            activeItemId={menu.activeItem?.id ?? null}
            onHighlight={menu.highlight}
            onSelect={input.selectMenuItem}
          />
        </div>
      ) : drawer ? (
        <div
          className={cn(
            "pointer-events-auto absolute inset-x-(--chat-composer-drawer-inset) z-0 flex flex-col",
            backgroundDrawerPosition,
          )}
          data-composer-drawer-layer="true"
          data-composer-reserves-space="true"
        >
          {drawer}
        </div>
      ) : null}
      <ComposerHost>
        <form
          className="relative z-10"
          data-chat-composer-form="true"
          onSubmit={(event) => {
            event.preventDefault();
            input.submit();
          }}
          onDragOver={(event) => {
            if (draggedFiles(event)) event.preventDefault();
          }}
          onDrop={(event) => {
            if (!draggedFiles(event)) return;
            event.preventDefault();
            input.addFiles(Array.from(event.dataTransfer.files));
          }}
        >
          <div className={composerMainSurfaceClassName()} data-chat-composer-main-surface="true">
            <div
              className="rounded-2xl transition-[background-color] duration-200"
              data-chat-composer-surface="true"
            >
              <div className="relative px-4 pb-2 pt-3.5 sm:pt-4" data-chat-composer-body="true">
                {input.attachments.length > 0 ? (
                  <ComposerAttachmentStrip
                    attachments={input.attachments}
                    onRemove={input.removeAttachment}
                    onRetry={input.retryAttachment}
                  />
                ) : null}
                <ComposerPromptEditor
                  editor={input.editor}
                  sessionId={sessionId}
                  isEmpty={input.isEmpty}
                  placeholder={placeholder}
                />
              </div>
              <div
                className="flex min-w-0 flex-nowrap items-center overflow-visible px-2 pb-2"
                data-chat-composer-footer="true"
              >
                <ComposerAttachButton onPickFiles={input.addFiles} />
                <div className="relative flex min-w-0 flex-1 flex-nowrap items-center justify-end gap-2">
                  <div
                    className="relative flex min-w-0 flex-1 items-center justify-end gap-0.5"
                    data-chat-composer-footer-controls="true"
                  >
                    {controls}
                    {picker ? <ProviderModelPicker picker={picker} /> : null}
                  </div>
                  {primaryAction ?? (
                    <SendButton disabled={!input.canSend} sending={input.sending} />
                  )}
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
