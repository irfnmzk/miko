import { ConnectModelButton } from "~/features/harnesses/connect-model-button";
import { useIsOwner } from "~/state/me-store";

export function ModelPickerConnect() {
  const isOwner = useIsOwner();
  return (
    <div className="flex w-screen max-w-90 flex-col items-start gap-3 p-4 max-sm:w-full max-sm:max-w-none">
      <p className="text-sm text-muted-foreground">
        {isOwner
          ? "No model is connected yet. Connect one to start chatting."
          : "No model is connected yet. The workspace owner connects models."}
      </p>
      {isOwner ? <ConnectModelButton size="sm" /> : null}
    </div>
  );
}
