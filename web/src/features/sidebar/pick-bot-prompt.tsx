import { PlusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { EmptyContent } from "~/components/ui/empty-content";
import { EmptyDescription } from "~/components/ui/empty-description";
import { EmptyHeader } from "~/components/ui/empty-header";
import { EmptyTitle } from "~/components/ui/empty-title";
import { startNewBot } from "~/state/new-chat-store";

export function PickBotPrompt() {
  return (
    <>
      <EmptyHeader className="max-w-none">
        <EmptyTitle>Pick a bot to continue</EmptyTitle>
        <EmptyDescription>Open a bot from the sidebar, or make a new one.</EmptyDescription>
      </EmptyHeader>
      <EmptyContent className="mx-auto mt-6 flex-row justify-center">
        <Button onClick={startNewBot}>
          <PlusIcon />
          New bot
        </Button>
      </EmptyContent>
    </>
  );
}
