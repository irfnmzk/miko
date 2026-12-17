import { Menu } from "@base-ui/react/menu";
import { CopyIcon, DownloadIcon, EllipsisIcon, ExternalLinkIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";

export function PageRowMenu({
  title,
  downloadUrl,
  downloadName,
  onOpen,
  onCopyPath,
}: {
  title: string;
  downloadUrl: string | null;
  downloadName: string;
  onOpen: () => void;
  onCopyPath: () => void;
}) {
  return (
    <Menu.Root>
      <Menu.Trigger
        render={<Button size="icon-xs" variant="ghost-muted" />}
        aria-label={`More actions for ${title}`}
      >
        <EllipsisIcon />
      </Menu.Trigger>
      <MenuPopup align="end">
        <MenuItem onClick={onOpen}>
          <ExternalLinkIcon />
          Open
        </MenuItem>
        {downloadUrl === null ? null : (
          <MenuItem render={<a href={downloadUrl} download={downloadName} />}>
            <DownloadIcon />
            Download
          </MenuItem>
        )}
        <MenuItem onClick={onCopyPath}>
          <CopyIcon />
          Copy path
        </MenuItem>
      </MenuPopup>
    </Menu.Root>
  );
}
