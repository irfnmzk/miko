import type { PageKind } from "~/features/pages/page-source";

export type ViewerKind = PageKind;

export interface ViewerTarget {
  url: string;
  kind: ViewerKind;
  title: string;
}
