import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

export type EmptyStateProps = {
  icon?: ReactNode;
  heading?: ReactNode;
  // Use h1 when this is the only heading to preserve the document outline.
  headingLevel?: 1 | 2;
  body: ReactNode;
  // Action emphasis varies by state, so callers control the layout.
  actions?: ReactNode;
  testId?: string;
  className?: string;
  headingClassName?: string;
  bodyClassName?: string;
};

// Keep "use client" off this component so it works in both server and client trees.
export function EmptyState({
  icon,
  heading,
  headingLevel = 2,
  body,
  actions,
  testId,
  className,
  headingClassName,
  bodyClassName,
}: EmptyStateProps) {
  const hasAbove = icon != null || heading != null;
  const HeadingTag = headingLevel === 1 ? "h1" : "h2";
  return (
    <div
      data-testid={testId}
      className={cn(
        "flex flex-col items-center rounded-lg border border-dashed border-border p-8 text-center",
        className,
      )}
    >
      {icon}
      {heading != null ? (
        <HeadingTag className={cn("mt-2 text-xl font-semibold", headingClassName)}>
          {heading}
        </HeadingTag>
      ) : null}
      <div className={cn(hasAbove && "mt-2", "text-sm text-muted-foreground", bodyClassName)}>
        {body}
      </div>
      {actions != null ? <div className="mt-6">{actions}</div> : null}
    </div>
  );
}
