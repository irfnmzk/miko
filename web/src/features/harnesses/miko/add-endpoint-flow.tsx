import { useState } from "react";

import { AddEndpointForm } from "~/features/harnesses/miko/add-endpoint-form";
import { ChooseModelsStep } from "~/features/harnesses/miko/choose-models-step";

export function AddEndpointFlow({ onDone }: { onDone: () => void }) {
  const [connected, setConnected] = useState(false);
  if (connected) return <ChooseModelsStep onDone={onDone} />;
  return <AddEndpointForm onAdded={() => setConnected(true)} />;
}
