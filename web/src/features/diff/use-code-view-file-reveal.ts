import { useEffect, useState } from "react";

import { createCodeViewFileReveal } from "~/features/diff/code-view-file-reveal";

export function useCodeViewFileReveal() {
  const [reveal] = useState(createCodeViewFileReveal);
  useEffect(() => reveal.flush());
  return reveal;
}
