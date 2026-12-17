import { EmptyContent } from "~/components/ui/empty-content";
import { EmptyDescription } from "~/components/ui/empty-description";
import { EmptyHeader } from "~/components/ui/empty-header";
import { EmptyTitle } from "~/components/ui/empty-title";
import { ConnectModelButton } from "~/features/harnesses/connect-model-button";
import { useIsOwner } from "~/state/me-store";

export function ConnectModelPrompt() {
  const isOwner = useIsOwner();
  return (
    <>
      <EmptyHeader className="max-w-none">
        <EmptyTitle>Connect a model to start chatting</EmptyTitle>
        <EmptyDescription>
          {isOwner
            ? "Add an OpenRouter key or any OpenAI-compatible endpoint, and your bots can start."
            : "The workspace owner connects the models your bots run on."}
        </EmptyDescription>
      </EmptyHeader>
      {isOwner ? (
        <EmptyContent className="mx-auto mt-6 flex-row justify-center">
          <ConnectModelButton />
        </EmptyContent>
      ) : null}
    </>
  );
}
