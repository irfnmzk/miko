import { PaperclipIcon } from "lucide-react";
import { useRef } from "react";

import { Button } from "~/components/ui/button";
import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";

export function ComposerAttachButton({ onPickFiles }: { onPickFiles: (files: File[]) => void }) {
  const input = useRef<HTMLInputElement>(null);
  return (
    <>
      <input
        ref={input}
        type="file"
        multiple
        className="hidden"
        onChange={(event) => {
          const files = Array.from(event.currentTarget.files ?? []);
          event.currentTarget.value = "";
          onPickFiles(files);
        }}
      />
      <LabeledTooltipTrigger
        render={
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            onPointerDown={(event) => event.preventDefault()}
            onClick={() => input.current?.click()}
            aria-label="Attach files"
          />
        }
        label="Attach files"
      >
        <PaperclipIcon className="translate-y-px" />
      </LabeledTooltipTrigger>
    </>
  );
}
