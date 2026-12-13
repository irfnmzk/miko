import { ArrowDownIcon, ArrowUpIcon } from "lucide-react";

import { CommandFooter } from "~/components/ui/command-footer";
import { Kbd } from "~/components/ui/kbd";
import { KeyHint } from "~/features/projects/key-hint";

export function AddProjectFooter({ enterLabel }: { enterLabel: string }) {
  return (
    <CommandFooter className="max-sm:flex-col max-sm:items-start">
      <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1.5">
        <KeyHint
          keys={
            <>
              <Kbd>
                <ArrowUpIcon />
              </Kbd>
              <Kbd>
                <ArrowDownIcon />
              </Kbd>
            </>
          }
          label="Navigate"
        />
        <KeyHint keys={<Kbd>Enter</Kbd>} label={enterLabel} />
        <KeyHint keys={<Kbd>Esc</Kbd>} label="Close" />
      </div>
    </CommandFooter>
  );
}
