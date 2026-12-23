import type { ReactElement } from "react";

export interface AppBarProps {
  title: string;
  brand?: boolean;
  onBack?: () => void;
  actions?: ReactElement;
}

export const appBarHeight = 56;
