"use client";

import { ChevronDown } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { cn } from "@/lib/utils";

type SplitButtonMenuItem = {
  key: string;
  icon?: ReactNode;
  label: ReactNode;
  onSelect: () => void;
  destructive?: boolean;
  disabled?: boolean;
  "data-testid"?: string;
};

type Props = {
  items: SplitButtonMenuItem[];
  triggerLabel: string;
  // Match the primary button’s variant and size so both segments look like one control.
  variant?: ComponentProps<typeof Button>["variant"];
  size?: ComponentProps<typeof Button>["size"];
  "data-testid"?: string;
};

// Callers render the primary action separately to control its state and element type.
export function SplitButtonMenu({
  items,
  triggerLabel,
  variant = "outline",
  size = "sm",
  "data-testid": testId,
}: Props) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          type="button"
          variant={variant}
          size={size}
          className="rounded-l-none border-l px-2"
          aria-label={triggerLabel}
          data-testid={testId}
        >
          <ChevronDown aria-hidden="true" className="h-4 w-4" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        {items.map((item) => (
          <DropdownMenuItem
            key={item.key}
            onSelect={item.onSelect}
            disabled={item.disabled}
            data-testid={item["data-testid"]}
            className={cn("gap-2", item.destructive && "text-destructive focus:text-destructive")}
          >
            {item.icon}
            {item.label}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
