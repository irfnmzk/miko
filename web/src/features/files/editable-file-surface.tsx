import { EditProvider, File, Virtualizer } from "@pierre/diffs/react";

import { diffThemeName, preferredHighlighter } from "~/features/diff/diff-theme";
import { fileSurfaceUnsafeCss } from "~/features/files/file-surface-css";
import {
  createFileEditor,
  useEditableFileSurface,
} from "~/features/files/use-editable-file-surface";
import type { Appearance } from "~/lib/use-appearance";

const virtualizerConfig = { overscrollSize: 600, intersectionObserverMargin: 1200 };

export function EditableFileSurface({
  sessionId,
  path,
  revision,
  contents,
  appearance,
  wordWrap,
}: {
  sessionId: string;
  path: string;
  revision: string;
  contents: string;
  appearance: Appearance;
  wordWrap: boolean;
}) {
  const surface = useEditableFileSurface({ sessionId, path, revision, contents });
  return (
    <EditProvider createEditor={createFileEditor}>
      <div ref={surface.surfaceRef} className="flex min-h-0 flex-1" data-file-editor>
        <Virtualizer
          className="file-preview-virtualizer min-h-0 flex-1 overflow-auto"
          config={virtualizerConfig}
        >
          <File
            file={surface.externalFile}
            edit={surface.editable}
            editorOptions={surface.editorOptions}
            onEditChange={surface.handleEditChange}
            options={{
              disableFileHeader: true,
              overflow: wordWrap ? "wrap" : "scroll",
              theme: diffThemeName(appearance),
              preferredHighlighter,
              themeType: appearance,
              unsafeCSS: fileSurfaceUnsafeCss,
              onPostRender: surface.handlePostRender,
            }}
            className="min-h-full"
          />
        </Virtualizer>
      </div>
    </EditProvider>
  );
}
