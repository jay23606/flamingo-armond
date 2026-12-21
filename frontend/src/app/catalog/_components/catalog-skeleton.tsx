import { SkeletonRows } from "@/components/layout/list-skeleton";
import { ListingPageShell } from "@/components/layout/listing-page-shell";
import { Skeleton } from "@/components/ui/skeleton";

// Matching the list layout prevents layout shifts while data loads.
export function CatalogSkeleton() {
  return (
    <ListingPageShell
      title={<Skeleton className="h-8 w-40" />}
      toolbar={<Skeleton className="h-10 w-full max-w-sm" />}
    >
      <SkeletonRows
        rowCount={6}
        ariaLabel="Loading catalog"
        testId="catalog-skeleton"
        className="space-y-2"
        rowClassName="rounded-md border border-border p-4 sm:py-3"
        renderRow={() => (
          <>
            <div className="flex items-baseline gap-3">
              <Skeleton className="h-5 min-w-0 flex-1" />
              <Skeleton className="h-5 w-14 shrink-0" />
            </div>
            <div className="mt-1.5 flex items-center gap-2">
              <Skeleton className="h-4 w-32" />
            </div>
          </>
        )}
      />
    </ListingPageShell>
  );
}
