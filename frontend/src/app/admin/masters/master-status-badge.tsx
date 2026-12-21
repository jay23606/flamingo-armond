"use client";

import { useTranslations } from "next-intl";
import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";

type Props = {
  published: boolean;
  className?: string;
  "data-testid"?: string;
};

// The label makes the status clear without relying on color alone.
export function MasterStatusBadge({ published, className, "data-testid": dataTestid }: Props) {
  const t = useTranslations("AdminMasters");
  return (
    <Badge
      variant="outline"
      role="status"
      data-testid={dataTestid}
      className={cn("gap-1.5", className)}
    >
      <span
        aria-hidden="true"
        className={cn("h-2 w-2 rounded-full", published ? "bg-success" : "bg-muted-foreground")}
      />
      {published ? t("statusPublished") : t("statusDraft")}
    </Badge>
  );
}
