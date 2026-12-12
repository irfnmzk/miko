import { cva, type VariantProps } from "class-variance-authority";
import type * as React from "react";

import { cn } from "~/lib/utils";

const alertVariants = cva("relative rounded-xl border px-3.5 py-3 text-card-foreground text-sm", {
  defaultVariants: {
    size: "default",
    surface: "default",
    variant: "default",
  },
  variants: {
    size: {
      default: "",
      compact: "px-3 py-2 text-xs [&_[data-slot=alert-description]]:gap-2",
    },
    surface: {
      default: "",
      glass: "alert-glass",
    },
    variant: {
      default: "bg-transparent dark:bg-input/32 [&_svg]:text-muted-foreground",
      error:
        "border-error/32 bg-error-surface text-error-foreground [&_[data-slot=alert-description]]:text-error-foreground/80 [&_svg]:text-error",
      info: "border-info/32 bg-info/4 [&_svg]:text-info",
      success: "border-success/32 bg-success/4 [&_svg]:text-success",
      warning:
        "border-warning/32 bg-warning-surface text-warning-foreground [&_[data-slot=alert-description]]:text-warning-foreground/80 [&_svg]:text-warning",
    },
  },
});

type AlertProps = Omit<React.ComponentProps<"div">, "children"> &
  VariantProps<typeof alertVariants> & {
    icon?: React.ReactNode;
    children: React.ReactNode;
  };

function Alert({ className, variant, size, surface, icon, children, ...props }: AlertProps) {
  return (
    <div
      className={cn(alertVariants({ size, surface, variant }), className)}
      data-slot="alert"
      data-variant={variant ?? "default"}
      role="alert"
      {...props}
    >
      <div className="flex flex-wrap items-start gap-2">
        {icon ? (
          <div className="flex h-lh w-4 shrink-0 items-center justify-center [&>svg]:size-4">
            {icon}
          </div>
        ) : null}
        <div className="flex min-w-0 grow basis-[min(10rem,calc(100%-1.5rem))] flex-col gap-0.5">
          {children}
        </div>
      </div>
    </div>
  );
}

export { Alert };
