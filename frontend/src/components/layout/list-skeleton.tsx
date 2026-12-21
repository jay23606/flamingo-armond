import type { ReactNode } from "react";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";

interface SkeletonRowsProps {
  rowCount: number;
  ariaLabel: string;
  testId: string;
  renderRow: () => ReactNode;
  className?: string;
  rowClassName?: string;
}

export function SkeletonRows({
  rowCount,
  ariaLabel,
  testId,
  renderRow,
  className,
  rowClassName,
}: SkeletonRowsProps) {
  return (
    <ul
      className={cn("space-y-3", className)}
      aria-busy="true"
      aria-label={ariaLabel}
      data-testid={testId}
    >
      {Array.from({ length: rowCount }).map((_, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: static placeholder rows have no stable id.
        <li key={i} className={rowClassName}>
          {renderRow()}
        </li>
      ))}
    </ul>
  );
}

interface ListSkeletonProps {
  rowCount?: number;
  ariaLabel: string;
  testId: string;
  renderRow: () => ReactNode;
  header?: ReactNode;
  className?: string;
  rowClassName?: string;
}

// Mirror the resolved page layout to prevent CLS while auth checks and the initial Apollo query resolve.
export function ListSkeleton({
  rowCount = 5,
  ariaLabel,
  testId,
  renderRow,
  header,
  className,
  rowClassName,
}: ListSkeletonProps) {
  return (
    <main className={cn("p-8", className)}>
      {header ?? (
        <>
          <div className="mb-6 flex items-center gap-4">
            <Skeleton className="h-8 w-24" />
            <Skeleton className="h-4 w-8" />
          </div>

          <div className="mb-6">
            <Skeleton className="h-10 w-full" />
          </div>
        </>
      )}

      <SkeletonRows
        rowCount={rowCount}
        ariaLabel={ariaLabel}
        testId={testId}
        renderRow={renderRow}
        rowClassName={cn("rounded-md border border-border", rowClassName)}
      />
    </main>
  );
}
