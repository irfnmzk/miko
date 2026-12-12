import { CircleAlertIcon } from "lucide-react";

import { Alert } from "~/components/ui/alert";
import { AlertDescription } from "~/components/ui/alert-description";

export function TurnErrorRow({ error }: { error: string }) {
  return (
    <div className="mx-auto w-fit max-w-[min(48rem,calc(100%-2rem))]">
      <Alert variant="error" surface="glass" data-variant="error" icon={<CircleAlertIcon />}>
        <AlertDescription className="whitespace-pre-wrap [overflow-wrap:anywhere]">
          {error}
        </AlertDescription>
      </Alert>
    </div>
  );
}
