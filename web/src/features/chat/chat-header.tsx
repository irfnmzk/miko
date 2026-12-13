import type { Project } from "~/api/types";
import { ProjectIcon } from "~/components/icons/project-icon";
import { projectDisplayName } from "~/features/sidebar/session-project";

const breadcrumbTextClassName =
  "block min-w-0 truncate [text-box:trim-both_cap_alphabetic] supports-[text-box:trim-both_cap_alphabetic]:py-1.5";

export function ChatHeader({ project, title }: { project: Project | null; title: string }) {
  return (
    <div className="flex min-w-0 flex-1 items-center gap-2 pr-24 sm:gap-3">
      <nav
        aria-label="Session breadcrumb"
        className="min-w-0 flex-1 overflow-clip [overflow-clip-margin:2px]"
      >
        <ol className="m-0 flex min-w-0 list-none items-center gap-2 p-0 text-sm sm:gap-3">
          <li className="flex min-w-0 shrink items-center font-medium text-muted-foreground">
            <span className="inline-flex min-w-0 max-w-full items-center gap-1.5 text-muted-foreground">
              <ProjectIcon project={project} className="size-3.5" />
              <span
                data-slot="workspace-breadcrumb-text"
                className="inline-flex min-w-0 max-w-full overflow-hidden overflow-x-clip overflow-y-visible whitespace-nowrap [&>span]:-mb-1 [&>span]:overflow-x-clip [&>span]:overflow-y-visible [&>span]:pb-1 [&>span]:[text-box:trim-both_cap_alphabetic]"
              >
                <span className="min-w-0 truncate" dir="auto">
                  {projectDisplayName(project)}
                </span>
              </span>
            </span>
          </li>
          <li aria-hidden="true" className="flex shrink-0 items-center text-icon-muted">
            <span data-slot="workspace-breadcrumb-text" className={breadcrumbTextClassName}>
              /
            </span>
          </li>
          <li
            aria-current="page"
            className="flex min-w-10 flex-1 items-center font-medium text-foreground"
          >
            <h2 aria-label={title} className="min-w-0 flex-1" dir="auto">
              <span data-slot="workspace-breadcrumb-text" className={breadcrumbTextClassName}>
                {title}
              </span>
            </h2>
          </li>
        </ol>
      </nav>
    </div>
  );
}
