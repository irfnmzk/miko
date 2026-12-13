import type { VariantProps } from "class-variance-authority";
import { createContext } from "react";

import type { toggleVariants } from "~/components/ui/toggle";

export type ToggleGroupStyle = VariantProps<typeof toggleVariants>;

export const ToggleGroupContext = createContext<ToggleGroupStyle>({
  size: "default",
  variant: "default",
});
