"use client";

import { animated, useSpring } from "@react-spring/web";
import { useDrag } from "@use-gesture/react";
import { Trash2 } from "lucide-react";
import { forwardRef, useCallback, useImperativeHandle, useRef } from "react";
import { useReducedMotion } from "@/lib/use-reduced-motion";

export interface SwipeableRowHandle {
  close(): void;
}

export interface SwipeableRowProps {
  children: React.ReactNode;
  onDelete: () => void;
  // Disabling gestures lets selection checkboxes receive touch events without interference.
  disabled?: boolean;
}

const COMMIT_THRESHOLD = 0.4;

// Callers must provide a delete affordance because reduced motion removes the swipe layer.
export const SwipeableRow = forwardRef<SwipeableRowHandle, SwipeableRowProps>(function SwipeableRow(
  { children, onDelete, disabled = false },
  ref,
) {
  const reducedMotion = useReducedMotion();

  if (reducedMotion) {
    return <>{children}</>;
  }

  return (
    <SwipeableRowInner ref={ref} onDelete={onDelete} disabled={disabled}>
      {children}
    </SwipeableRowInner>
  );
});

const SwipeableRowInner = forwardRef<SwipeableRowHandle, SwipeableRowProps>(
  function SwipeableRowInner({ children, onDelete, disabled }, ref) {
    const rowRef = useRef<HTMLDivElement>(null);

    const [{ x }, api] = useSpring(() => ({
      x: 0,
      config: { tension: 520, friction: 38 },
    }));

    const startDeleteAnimation = useCallback(
      (onComplete: () => void) => {
        const rowWidth = rowRef.current?.offsetWidth ?? 300;
        Promise.all(api.start({ x: -rowWidth }))
          .then(() => {
            onComplete();
          })
          .catch((err) => {
            console.warn("[swipeable-row] delete animation interrupted; committing anyway", {
              name: err instanceof Error ? err.name : "unknown",
            });
            onComplete();
          });
      },
      [api],
    );

    useImperativeHandle(ref, () => ({
      close() {
        api.start({ x: 0 });
      },
    }));

    const bind = useDrag(
      ({ active, movement: [mx, my], last, cancel }) => {
        if (disabled) {
          cancel();
          return;
        }

        // Ignore predominantly vertical movements so the user can still scroll.
        const isHorizontal = Math.abs(mx) >= Math.abs(my);
        if (!isHorizontal && !last) return;

        const clampedMx = Math.min(mx, 0);

        const rowWidth = rowRef.current?.offsetWidth ?? 300;
        const fraction = Math.abs(clampedMx) / rowWidth;

        if (last) {
          if (isHorizontal && fraction >= COMMIT_THRESHOLD) {
            startDeleteAnimation(onDelete);
          } else {
            api.start({ x: 0 });
          }
          return;
        }

        if (active) {
          api.start({ x: clampedMx, immediate: true });
        }
      },
      {
        filterTaps: true,
        pointer: { capture: false },
        rubberband: true,
        threshold: 4,
      },
    );

    return (
      <div ref={rowRef} className="relative overflow-hidden" data-testid="swipeable-row-container">
        {!disabled && (
          <div
            aria-hidden
            className="pointer-events-none absolute inset-0 flex items-center justify-end bg-destructive pr-6"
          >
            <Trash2 className="h-5 w-5 text-destructive-foreground" />
          </div>
        )}

        <animated.div
          {...bind()}
          style={{ x, touchAction: "pan-y", position: "relative" }}
          className="bg-background"
          data-testid="swipeable-row"
        >
          {children}
        </animated.div>
      </div>
    );
  },
);
