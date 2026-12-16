import { FileImageIcon, FileTextIcon, PanelsTopLeftIcon } from "lucide-react";

import type { PageKind } from "~/features/pages/page-source";

export const pageKindIcons: Record<PageKind, typeof FileTextIcon> = {
  html: PanelsTopLeftIcon,
  image: FileImageIcon,
  markdown: FileTextIcon,
};
