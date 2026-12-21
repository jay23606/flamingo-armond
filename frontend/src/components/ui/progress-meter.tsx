export type ProgressMeterProps = {
  value: number;
  max: number;
  label: string;
};

// CSS ignores NaN% widths, leaving the fill at full width and falsely indicating 100%.
export function ProgressMeter({ value, max, label }: ProgressMeterProps) {
  const safeValue = Number.isFinite(value) ? value : 0;
  const pct = max > 0 ? Math.min(100, Math.max(0, (safeValue / max) * 100)) : 0;

  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuenow={Math.round(pct)}
      aria-valuemin={0}
      aria-valuemax={100}
      className="h-2 w-full overflow-hidden rounded-full bg-muted"
    >
      <div className="h-full rounded-full bg-brand-primary" style={{ width: `${pct}%` }} />
    </div>
  );
}
