"use client";

// Sonner can pause toast auto-close, so the commit timer explicitly dismisses the toast.

import { usePathname } from "next/navigation";
import { useTranslations } from "next-intl";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
} from "react";
import { toast } from "sonner";

const UNDO_DELAY_MS = 5000;

interface PendingDelete {
  id: string;
  retainAcrossNavigation: boolean;
  timerId: ReturnType<typeof setTimeout>;
  toastId: string | number | undefined;
  commitDelete: () => Promise<unknown>;
  optimisticRollback: () => void;
  onCommitFailed?: (err: unknown) => void;
}

export interface ScheduleDeleteOptions {
  id: string;
  label: string;
  retainAcrossNavigation?: boolean;
  optimisticRollback: () => void;
  commitDelete: () => Promise<unknown>;
  onCommitFailed?: (err: unknown) => void;
}

export interface ScheduleDeleteHandle {
  undo(): void;
}

export interface UndoDeleteAPI {
  scheduleDelete(opts: ScheduleDeleteOptions): ScheduleDeleteHandle;
  flushPendingDeletes(): Promise<void>;
  pendingCount(): number;
  isDeleting(id: string): boolean;
}

const UndoDeleteContext = createContext<UndoDeleteAPI | null>(null);

export function UndoDeleteProvider({ children }: { children: ReactNode }) {
  const pendingRef = useRef<Map<string, PendingDelete>>(new Map());
  const committingRef = useRef(new Set<PendingDelete>());
  const pathname = usePathname();
  const previousPathnameRef = useRef(pathname);
  const t = useTranslations("Common");
  const undoLabel = t("undo");

  const startCommit = useCallback((entry: PendingDelete) => {
    clearTimeout(entry.timerId);
    committingRef.current.add(entry);
    pendingRef.current.delete(entry.id);
  }, []);

  const flushDeletes = useCallback(
    async (includeRetained: boolean): Promise<void> => {
      const entries = Array.from(pendingRef.current.values()).filter(
        (entry) => includeRetained || !entry.retainAcrossNavigation,
      );
      for (const entry of entries) startCommit(entry);
      await Promise.allSettled(
        entries.map(async (entry) => {
          if (entry.toastId !== undefined) toast.dismiss(entry.toastId);
          try {
            await entry.commitDelete();
          } catch (commitErr) {
            try {
              entry.optimisticRollback();
            } catch (rollbackErr) {
              console.warn("[undo-delete] optimisticRollback threw during flush", {
                errName: rollbackErr instanceof Error ? rollbackErr.name : "unknown",
              });
            }
            entry.onCommitFailed?.(commitErr);
          } finally {
            committingRef.current.delete(entry);
          }
        }),
      );
    },
    [startCommit],
  );

  const flushPendingDeletes = useCallback(() => flushDeletes(true), [flushDeletes]);

  const cancelPending = useCallback((id: string, expectedEntry?: PendingDelete): boolean => {
    const entry = pendingRef.current.get(id);
    if (!entry || (expectedEntry !== undefined && entry !== expectedEntry)) return false;
    clearTimeout(entry.timerId);
    pendingRef.current.delete(id);
    return true;
  }, []);

  const scheduleDelete = useCallback(
    (opts: ScheduleDeleteOptions): ScheduleDeleteHandle => {
      const { id, label, optimisticRollback, commitDelete, onCommitFailed } = opts;

      if (!id) {
        throw new Error("undo-delete: id must be a non-empty string");
      }

      const existing = pendingRef.current.get(id);
      if (existing !== undefined) {
        console.warn(
          "[undo-delete] re-scheduling pending id; committing prior delete immediately",
          {
            id,
          },
        );
        startCommit(existing);
        if (existing.toastId !== undefined) toast.dismiss(existing.toastId);
        // The new schedule is authoritative, and a failure banner would be misleading
        // because the item is already removed from view and there is no retry path.
        void (async () => {
          try {
            await existing.commitDelete();
          } catch (err) {
            console.warn("[undo-delete] prior pending delete commit failed on re-schedule", {
              id,
              errName: err instanceof Error ? err.name : "unknown",
            });
          } finally {
            committingRef.current.delete(existing);
          }
        })();
      }

      let toastId: PendingDelete["toastId"];
      let entry: PendingDelete;

      const commit = async () => {
        if (pendingRef.current.get(id) !== entry) return;
        startCommit(entry);
        if (toastId !== undefined) toast.dismiss(toastId);
        try {
          await commitDelete();
        } catch (commitErr) {
          try {
            optimisticRollback();
          } catch (rollbackErr) {
            console.warn("[undo-delete] optimisticRollback threw during commit failure", {
              id,
              errName: rollbackErr instanceof Error ? rollbackErr.name : "unknown",
            });
          }
          onCommitFailed?.(commitErr);
        } finally {
          committingRef.current.delete(entry);
        }
      };

      const timerId = setTimeout(commit, UNDO_DELAY_MS);

      const handle: ScheduleDeleteHandle = {
        undo() {
          if (!cancelPending(id, entry)) return;
          if (toastId !== undefined) toast.dismiss(toastId);
          optimisticRollback();
        },
      };

      toastId = toast(label, {
        duration: UNDO_DELAY_MS,
        action: {
          label: undoLabel,
          onClick: () => handle.undo(),
        },
      });

      entry = {
        id,
        retainAcrossNavigation: opts.retainAcrossNavigation ?? false,
        timerId,
        toastId,
        commitDelete,
        optimisticRollback,
        onCommitFailed,
      };
      pendingRef.current.set(id, entry);

      return handle;
    },
    [cancelPending, startCommit, undoLabel],
  );

  const pendingCount = useCallback((): number => {
    return pendingRef.current.size;
  }, []);

  const isDeleting = useCallback((id: string): boolean => {
    if (pendingRef.current.has(id)) return true;
    for (const entry of committingRef.current) {
      if (entry.id === id) return true;
    }
    return false;
  }, []);

  useEffect(() => {
    if (previousPathnameRef.current === pathname) return;
    const prev = previousPathnameRef.current;
    previousPathnameRef.current = pathname;
    void flushDeletes(false).catch((err) => {
      console.warn("[UndoDeleteProvider] flushPendingDeletes on pathname change failed", {
        from: prev,
        to: pathname,
        errName: err instanceof Error ? err.name : "unknown",
      });
    });
  }, [pathname, flushDeletes]);

  // Browsers may cancel pending fetch requests during beforeunload.
  // sendBeacon cannot attach the Authorization header required by the GraphQL endpoint.
  useEffect(() => {
    function onBeforeUnload() {
      if (pendingRef.current.size === 0) return;
      console.warn(
        "[UndoDeleteProvider] flushPendingDeletes on beforeunload — may be cancelled by browser",
      );
      void flushPendingDeletes();
    }
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => window.removeEventListener("beforeunload", onBeforeUnload);
  }, [flushPendingDeletes]);

  const api = useMemo(
    () => ({ scheduleDelete, flushPendingDeletes, pendingCount, isDeleting }),
    [scheduleDelete, flushPendingDeletes, pendingCount, isDeleting],
  );

  return <UndoDeleteContext.Provider value={api}>{children}</UndoDeleteContext.Provider>;
}

export function useUndoDelete(): UndoDeleteAPI {
  const ctx = useContext(UndoDeleteContext);
  if (!ctx) throw new Error("useUndoDelete must be called inside <UndoDeleteProvider>");
  return ctx;
}
