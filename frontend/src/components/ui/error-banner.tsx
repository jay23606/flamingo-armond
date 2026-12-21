import type { HTMLAttributes } from "react";
import { cn } from "@/lib/utils";

export function ErrorBanner({ className, children, ...props }: HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      role="alert"
      className={cn("rounded-md bg-destructive/10 p-3 text-sm text-destructive", className)}
      {...props}
    >
      {children}
    </div>
  );
}
