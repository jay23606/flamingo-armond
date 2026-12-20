import type { RefObject } from "react";
import { Button } from "@/components/ui/button";
import { ErrorBanner } from "@/components/ui/error-banner";

interface ConnectionListFooterProps {
  sentinelRef: RefObject<HTMLDivElement | null>;
  fetchMoreError: string | null;
  onRetry: () => void;
  fetchingMore: boolean;
  hasNextPage: boolean;
  retryLabel: string;
  loadingMoreLabel: string;
  testIdPrefix: string;
}

// The observer attaches via the ref, so the sentinel's tree position is irrelevant.
export function ConnectionListFooter({
  sentinelRef,
  fetchMoreError,
  onRetry,
  fetchingMore,
  hasNextPage,
  retryLabel,
  loadingMoreLabel,
  testIdPrefix,
}: ConnectionListFooterProps) {
  return (
    <>
      <div ref={sentinelRef} aria-hidden="true" data-testid={`${testIdPrefix}-sentinel`} />

      {fetchMoreError && (
        <ErrorBanner
          className="mt-3 flex flex-col items-center gap-2"
          data-testid={`${testIdPrefix}-fetch-more-error`}
        >
          <span>{fetchMoreError}</span>
          <Button type="button" variant="outline" size="sm" onClick={onRetry}>
            {retryLabel}
          </Button>
        </ErrorBanner>
      )}

      {!fetchMoreError && fetchingMore && hasNextPage && (
        <p
          className="mt-3 text-center text-xs text-muted-foreground"
          data-testid={`${testIdPrefix}-loading-more`}
        >
          {loadingMoreLabel}
        </p>
      )}
    </>
  );
}
