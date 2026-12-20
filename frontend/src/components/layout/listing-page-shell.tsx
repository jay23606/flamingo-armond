import type { ReactNode } from "react";

interface ListingPageShellProps {
  title: ReactNode;
  count?: number;
  countLabel?: ReactNode;
  description?: ReactNode;
  primaryActions?: ReactNode;
  toolbar?: ReactNode;
  children: ReactNode;
}

export function ListingPageShell({
  title,
  count,
  countLabel,
  description,
  primaryActions,
  toolbar,
  children,
}: ListingPageShellProps) {
  return (
    <main className="flex flex-1 flex-col gap-4 p-8 sm:gap-6">
      <div
        data-slot="page-header"
        className="flex flex-col items-center gap-2 text-center md:flex-row md:items-center md:justify-between md:gap-4 md:text-left"
      >
        <div className="flex flex-col items-center gap-1 md:items-start">
          <div className="flex flex-col items-center gap-1 md:flex-row md:items-baseline md:gap-2">
            <h1 className="text-page-title font-bold leading-tight tracking-normal">{title}</h1>
            {count != null && (
              <span className="inline-flex items-center rounded-full border bg-muted px-2.5 py-0.5 text-sm font-medium text-muted-foreground tabular-nums">
                {countLabel ?? count}
              </span>
            )}
          </div>
          {description != null && <div className="text-muted-foreground">{description}</div>}
        </div>
        {primaryActions != null && (
          <div className="flex items-center justify-center gap-2 md:justify-end">
            {primaryActions}
          </div>
        )}
      </div>
      {toolbar != null && <div data-slot="toolbar">{toolbar}</div>}
      {children}
    </main>
  );
}
