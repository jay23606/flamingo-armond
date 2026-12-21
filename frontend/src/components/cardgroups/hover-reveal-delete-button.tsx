"use client";

import { Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";

export type HoverRevealDeleteButtonProps = {
  onDelete: () => void;
  ariaLabel: string;
  disabled?: boolean;
  "data-testid"?: string;
};

// Keep the control outside the row link or edit target to avoid consuming delete clicks.
// Reduced-motion visibility is essential because SwipeableRow removes the swipe affordance.
// Pair opacity with pointer-events here because opacity alone leaves hidden buttons clickable.
export function HoverRevealDeleteButton({
  onDelete,
  ariaLabel,
  disabled,
  "data-testid": dataTestid,
}: HoverRevealDeleteButtonProps) {
  return (
    <Button
      type="button"
      variant="outline"
      size="icon"
      onClick={onDelete}
      disabled={disabled}
      aria-label={ariaLabel}
      data-testid={dataTestid}
      className="pointer-events-none opacity-0 sm:group-hover:pointer-events-auto sm:group-hover:opacity-100 sm:group-focus-within:pointer-events-auto sm:group-focus-within:opacity-100 motion-reduce:pointer-events-auto motion-reduce:opacity-100 transition-opacity"
    >
      <Trash2 aria-hidden="true" className="h-4 w-4" />
    </Button>
  );
}
