import { FolderTreeIcon, WrapTextIcon } from "lucide-react";

import { FileBreadcrumbs } from "~/features/files/file-breadcrumbs";
import { FileSurfaceAction } from "~/features/files/file-surface-action";
import { fileSurfaceSubheaderClassName } from "~/features/files/file-surface-css";

export function OpenFileHeader({
  rootLabel,
  path,
  showsText,
  wordWrap,
  explorerOpen,
  onToggleWordWrap,
  onToggleExplorer,
}: {
  rootLabel: string;
  path: string;
  showsText: boolean;
  wordWrap: boolean;
  explorerOpen: boolean;
  onToggleWordWrap: () => void;
  onToggleExplorer: () => void;
}) {
  return (
    <div className={fileSurfaceSubheaderClassName} data-surface-subheader>
      <div className="min-w-0 flex-1 overflow-x-auto [scrollbar-width:none]" data-file-breadcrumbs>
        <div className="flex h-full w-max min-w-full items-center text-xs">
          <FileBreadcrumbs rootLabel={rootLabel} path={path} />
        </div>
      </div>
      {showsText ? (
        <FileSurfaceAction
          label={wordWrap ? "Disable word wrap" : "Enable word wrap"}
          pressed={wordWrap}
          onPress={onToggleWordWrap}
        >
          <WrapTextIcon className="size-3.5" />
        </FileSurfaceAction>
      ) : null}
      <FileSurfaceAction
        label={explorerOpen ? "Hide file explorer" : "Show file explorer"}
        pressed={explorerOpen}
        onPress={onToggleExplorer}
      >
        <FolderTreeIcon className="size-3.5" />
      </FileSurfaceAction>
    </div>
  );
}
