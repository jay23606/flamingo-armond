import { useLayoutEffect, useRef, useState } from "react";

type FitParams = {
  availableWidth: number;
  intrinsicWidth: number;
  maxPx: number;
  minPx: number;
};

// For a given string, text width scales roughly linearly with font size.
export function computeFitFontSize({
  availableWidth,
  intrinsicWidth,
  maxPx,
  minPx,
}: FitParams): number {
  if (availableWidth <= 0 || intrinsicWidth <= 0) return maxPx;
  if (intrinsicWidth <= availableWidth) return maxPx;
  const scaled = Math.floor((maxPx * availableWidth) / intrinsicWidth);
  return Math.max(minPx, scaled);
}

// Binary search assumes that if a size fits, every smaller size also fits.
export function solveFitBySearch(
  fits: (px: number) => boolean,
  minPx: number,
  maxPx: number,
): number {
  let lo = minPx;
  let hi = Math.floor(maxPx);
  let best = minPx;
  while (lo <= hi) {
    const mid = Math.floor((lo + hi) / 2);
    if (fits(mid)) {
      best = mid;
      lo = mid + 1;
    } else {
      hi = mid - 1;
    }
  }
  return best;
}

function measureLineCount(el: HTMLElement, fontPx: number): number {
  if (el.scrollHeight <= 0) return 0;
  let lineHeightPx = Number.parseFloat(getComputedStyle(el).lineHeight);
  if (!Number.isFinite(lineHeightPx) || lineHeightPx <= 0) {
    // The fallback matches the headword’s leading-tight line height.
    lineHeightPx = fontPx * 1.25;
  }
  return Math.round(el.scrollHeight / lineHeightPx);
}

export function useFitText<T extends HTMLElement>(
  text: string,
  maxPx: number,
  minPx: number,
  maxLines?: number,
): { ref: React.RefObject<T | null>; fontPx: number } {
  const ref = useRef<T>(null);
  const [fontPx, setFontPx] = useState(maxPx);

  // biome-ignore lint/correctness/useExhaustiveDependencies: `text` is a trigger-only dependency; the effect re-measures `scrollWidth`/`scrollHeight` when the card term changes but does not reference `text` in its body. Removing it (Biome's offered fix) would pin the font to the previous term's dimensions.
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;

    const measure = () => {
      // A fixed reference size keeps the ratio independent of the current font size.
      el.style.fontSize = `${maxPx}px`;
      const widthFit = computeFitFontSize({
        availableWidth: el.clientWidth,
        intrinsicWidth: el.scrollWidth,
        maxPx,
        minPx,
      });

      let next = widthFit;
      if (maxLines && maxLines > 0) {
        el.style.fontSize = `${widthFit}px`;
        if (measureLineCount(el, widthFit) > maxLines) {
          next = solveFitBySearch(
            (px) => {
              el.style.fontSize = `${px}px`;
              return measureLineCount(el, px) <= maxLines;
            },
            minPx,
            widthFit,
          );
        }
      }

      // Avoid painting an intermediate size or letting a re-render restore stale dimensions.
      el.style.fontSize = `${next}px`;
      setFontPx(next);
    };

    measure();

    if (typeof ResizeObserver === "undefined") return;

    // Observing the text itself risks a resize loop when its font size changes.
    const target = el.parentElement ?? el;
    const observer = new ResizeObserver(measure);
    observer.observe(target);
    return () => observer.disconnect();
  }, [text, maxPx, minPx, maxLines]);

  return { ref, fontPx };
}
