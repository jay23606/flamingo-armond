"use client";

import { CircleHelp } from "lucide-react";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";

export function StatHint({
  title,
  body,
  ariaLabel,
}: {
  title: string;
  body: string;
  ariaLabel: string;
}) {
  return (
    <Popover>
      <PopoverTrigger
        aria-label={ariaLabel}
        className="text-muted-foreground transition-colors hover:text-foreground focus-visible:text-foreground focus-visible:outline-none"
      >
        <CircleHelp aria-hidden="true" className="h-4 w-4" />
      </PopoverTrigger>
      <PopoverContent side="top">
        <p className="text-sm font-semibold">{title}</p>
        <p className="mt-1 text-xs text-muted-foreground">{body}</p>
      </PopoverContent>
    </Popover>
  );
}
