import { ListSkeleton } from "@/components/layout/list-skeleton";
import { Skeleton } from "@/components/ui/skeleton";

// Matching the loaded layout prevents layout shifts during auth and the initial query.
export function AdminUsersSkeleton() {
  return (
    <ListSkeleton
      ariaLabel="Loading users"
      testId="admin-users-skeleton"
      renderRow={() => (
        <div className="flex flex-col gap-4 px-4 py-3 md:flex-row md:items-start">
          <div className="flex min-w-0 flex-1 items-start gap-4">
            <Skeleton className="h-10 w-10 shrink-0 rounded-full" />
            <div className="min-w-0 flex-1 space-y-1">
              <Skeleton className="h-4 w-40" />
              <Skeleton className="h-3 w-64" />
            </div>
          </div>
          <Skeleton className="h-8 w-16 self-start" />
        </div>
      )}
    />
  );
}
