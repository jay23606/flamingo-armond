import { useApolloClient, useMutation } from "@apollo/client/react";
import { useTranslations } from "next-intl";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { RATING_META, SWIPE_RATING, type SwipeDirection } from "@/components/learn/types";
import type { HandleSwipeInput, LearnNextDueCardsQuery } from "@/generated/graphql";
import { getBackendErrorBanner } from "@/lib/apollo/errors";
import { learnDayKey } from "@/lib/learn/learn-day";
import {
  HandleSwipeMutation,
  LEARN_PAGE_LIMIT,
  LearnNextDueCardsQuery as LearnNextDueCardsDocument,
} from "../queries";
import {
  type CompletionCheck,
  type LearnQueueStatus,
  learnQueueStatus,
  mergePrefetchedCards,
} from "./learn-queue";

export type LearnCard = LearnNextDueCardsQuery["learnNextDueCards"][number];
type Rating = HandleSwipeInput["rating"];
export const PREFETCH_THRESHOLD = 5;

function ratingFromDirection(direction: SwipeDirection): Rating {
  return SWIPE_RATING[RATING_META[direction].tone];
}

export interface UseLearnQueueInput {
  cardgroupId: string;
  initialCards: LearnCard[];
  swipeSaveFailedMessage: string;
}

export interface LearnQueue {
  status: LearnQueueStatus;
  completionCheckError: string | null;
  retryCompletionCheck: () => void;
  queue: LearnCard[];
  errorMessage: string | null;
  retryFailedSwipe: (() => void) | null;
  onSwipe: (card: LearnCard, direction: SwipeDirection) => Promise<void>;
}

export function useLearnQueue({
  cardgroupId,
  initialCards,
  swipeSaveFailedMessage,
}: UseLearnQueueInput): LearnQueue {
  const client = useApolloClient();
  const tRetry = useTranslations("LearnSwipeRetry");
  const [{ queue, check }, setSession] = useState<{ queue: LearnCard[]; check: CompletionCheck }>({
    queue: initialCards,
    check: initialCards.length === 0 ? "confirmed" : "idle",
  });
  const [pendingSwipes, setPendingSwipes] = useState(0);
  const [completionCheckError, setCompletionCheckError] = useState<string | null>(null);
  const generationRef = useRef(0);
  const sentGenerationRef = useRef<number | null>(null);
  const status = learnQueueStatus(queue.length, check);

  const [localError, setLocalError] = useState<string | null>(null);
  const [failedSwipe, setFailedSwipe] = useState<{
    card: LearnCard;
    rating: Rating;
    learnDay: string;
  } | null>(null);
  const [handleSwipe, { error }] = useMutation(HandleSwipeMutation);
  const backendError = useMemo(() => getBackendErrorBanner(error), [error]);

  const retryCompletionCheck = useCallback(() => {
    if (status !== "check-failed") return;
    generationRef.current++;
    setCompletionCheckError(null);
    setSession((current) => ({ ...current, check: "idle" }));
  }, [status]);

  // React 18 Strict Mode runs effect setup again after cleanup.
  const isMountedRef = useRef(true);
  useEffect(() => {
    isMountedRef.current = true;
    return () => {
      isMountedRef.current = false;
    };
  }, []);

  const prefetchInFlightRef = useRef(false);
  // Keeping a failed swipe ID is safe because the card returns to the queue for retry.
  const swipedThisSessionRef = useRef<Set<string>>(new Set());
  // An empty pool would trigger redundant requests on every remaining swipe.
  // Exhaustion is temporary because new cards and newly eligible reviews can refill the pool.
  // Reviews must be due before the JST day ends and last reviewed before both JST and UTC midnight.
  const exhaustedRef = useRef(false);
  const exhaustedForCardgroupRef = useRef(cardgroupId);
  // The server can serve swiped cards again after midnight JST.
  const learnDayRef = useRef(learnDayKey());

  // Resetting only in the effect would erase the first swipe ID after midnight, letting a racing prefetch restore that card.
  const syncLearnDay = useCallback(() => {
    const today = learnDayKey();
    if (learnDayRef.current === today) return;
    learnDayRef.current = today;
    exhaustedRef.current = false;
    swipedThisSessionRef.current = new Set();
  }, []);

  useEffect(() => {
    if (exhaustedForCardgroupRef.current !== cardgroupId) {
      exhaustedForCardgroupRef.current = cardgroupId;
      exhaustedRef.current = false;
      swipedThisSessionRef.current = new Set();
    }
    syncLearnDay();
    if (queue.length === 0 || queue.length > PREFETCH_THRESHOLD) return;
    if (prefetchInFlightRef.current) return;
    if (exhaustedRef.current) return;
    prefetchInFlightRef.current = true;
    client
      .query({
        query: LearnNextDueCardsDocument,
        variables: { cardgroupId, limit: LEARN_PAGE_LIMIT },
        fetchPolicy: "network-only",
      })
      .then((result) => {
        if (!isMountedRef.current) return;
        const incoming = result.data?.learnNextDueCards ?? [];
        // A swipe can remove a card while the request is pending.
        // The exhaustion write is idempotent under Strict Mode’s double invocation.
        setSession((current) => {
          const merged = mergePrefetchedCards(
            current.queue,
            incoming,
            { dayKey: learnDayRef.current, ids: swipedThisSessionRef.current },
            learnDayRef.current,
          );
          exhaustedRef.current = merged.exhausted;
          return { ...current, queue: merged.queue };
        });
      })
      .catch((err) => {
        // Prefetch failures must not interrupt learning. Backend messages may contain user input.
        console.warn("[learn] prefetch failed", {
          cardgroupId,
          name: err instanceof Error ? err.name : "unknown",
        });
      })
      .finally(() => {
        prefetchInFlightRef.current = false;
      });
  }, [queue.length, cardgroupId, client, syncLearnDay]);

  useEffect(() => {
    if (queue.length !== 0 || pendingSwipes !== 0 || check !== "idle") return;
    const generation = generationRef.current;
    if (sentGenerationRef.current === generation) return;
    sentGenerationRef.current = generation;

    client
      .query({
        query: LearnNextDueCardsDocument,
        variables: { cardgroupId, limit: LEARN_PAGE_LIMIT },
        fetchPolicy: "network-only",
        // A prefetch may have started before the last save or may never settle.
        context: { queryDeduplication: false },
      })
      .then(({ data }) => {
        if (!isMountedRef.current) return;
        syncLearnDay();
        const dayKey = learnDayRef.current;
        const incoming = data?.learnNextDueCards ?? [];
        setSession((current) => {
          const merged = mergePrefetchedCards(
            current.queue,
            incoming,
            { dayKey, ids: swipedThisSessionRef.current },
            dayKey,
          );
          return {
            queue: merged.queue,
            check:
              generation === generationRef.current && merged.exhausted
                ? "confirmed"
                : current.check,
          };
        });
      })
      .catch((err) => {
        if (!isMountedRef.current || generation !== generationRef.current) return;
        console.warn("[learn] completion check failed", {
          cardgroupId,
          name: err instanceof Error ? err.name : "unknown",
        });
        setCompletionCheckError(getBackendErrorBanner(err) ?? null);
        setSession((current) => ({ ...current, check: "failed" }));
      });
  }, [queue.length, pendingSwipes, check, cardgroupId, client, syncLearnDay]);

  // Retries need the original rating without another gesture.
  const applySwipe = useCallback(
    async (card: LearnCard, rating: Rating) => {
      setPendingSwipes((count) => count + 1);
      generationRef.current++;
      setCompletionCheckError(null);
      setLocalError(null);
      setFailedSwipe(null);
      // Optimistic removal can trigger a prefetch before the mutation continuation runs.
      syncLearnDay();
      const learnDay = learnDayRef.current;
      swipedThisSessionRef.current.add(card.id);
      setSession((current) => ({
        check: "idle",
        queue: current.queue.filter((candidate) => candidate.id !== card.id),
      }));

      const result = await handleSwipe({
        variables: { input: { cardId: card.id, cardgroupId, rating } },
        // Apollo v3 can fail to roll back optimistic writes on typed errors such as InputValidationError.
      }).catch((err) => {
        // Backend messages may contain user input.
        console.error("[LearnClient] handleSwipe rejected", {
          cardId: card.id,
          cardgroupId,
          name: err instanceof Error ? err.name : "unknown",
        });
        if (!isMountedRef.current) return null;
        setSession((current) => ({
          ...current,
          queue: [card, ...current.queue.filter((candidate) => candidate.id !== card.id)],
        }));
        setLocalError(swipeSaveFailedMessage);
        setFailedSwipe({ card, rating, learnDay });
        return null;
      });

      if (isMountedRef.current) {
        setPendingSwipes((count) => count - 1);
      }
      if (!result) return;

      const payload = result.data?.handleSwipe;
      if (payload?.__typename === "HandleSwipeSuccess") {
        // Other cards may have become eligible since the last prefetch.
        exhaustedRef.current = false;
        return;
      }

      if (payload?.__typename === "InputValidationError") {
        // Repeated rejections indicate a stale prefetch. Messages may contain user-authored card content.
        console.warn("[LearnClient] handleSwipe InputValidationError", {
          cardId: card.id,
          cardgroupId,
          field: payload.field,
        });
        return;
      }

      // TypeScript narrows the payload to never after all known variants are handled.
      const unknownPayload = payload as unknown as { __typename?: string } | null | undefined;
      console.warn("[LearnClient] handleSwipe unexpected payload", {
        typename: unknownPayload?.__typename ?? null,
        cardId: card.id,
        cardgroupId,
      });
    },
    [cardgroupId, handleSwipe, syncLearnDay, swipeSaveFailedMessage],
  );

  const retrySwipe = useCallback(() => {
    if (!failedSwipe) return;
    if (learnDayKey() === failedSwipe.learnDay) {
      void applySwipe(failedSwipe.card, failedSwipe.rating);
      return;
    }
    setFailedSwipe(null);
    setLocalError(tRetry("expired"));
  }, [applySwipe, failedSwipe, tRetry]);

  const onSwipe = useCallback(
    (card: LearnCard, direction: SwipeDirection) =>
      applySwipe(card, ratingFromDirection(direction)),
    [applySwipe],
  );

  return {
    queue,
    status,
    completionCheckError,
    retryCompletionCheck,
    errorMessage: localError ?? backendError ?? null,
    retryFailedSwipe: failedSwipe ? retrySwipe : null,
    onSwipe,
  };
}
