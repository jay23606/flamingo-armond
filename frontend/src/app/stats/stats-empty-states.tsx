"use client";

import { CircleCheck, FilePlus2, Sprout, TrendingUp } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { buttonVariants } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";

// Each state needs a different combination of actions, with at most one filled brand action.

export function WelcomeEmpty() {
  const t = useTranslations("Stats");
  return (
    <EmptyState
      icon={<Sprout aria-hidden="true" className="h-8 w-8 text-muted-foreground" />}
      heading={t("emptyNewUser")}
      body={t("emptyNewUserBody")}
      bodyClassName="mx-auto max-w-md"
      actions={
        <div className="flex flex-col items-center justify-center gap-3 sm:flex-row">
          <Link href="/catalog" className={buttonVariants({ variant: "brand" })}>
            {t("emptyBrowseCatalog")}
          </Link>
          <Link href="/cardgroups/new" className={buttonVariants({ variant: "outline" })}>
            {t("emptyCreateDeck")}
          </Link>
        </div>
      }
    />
  );
}

export function EmptyDeckEmpty() {
  const t = useTranslations("Stats");
  return (
    <EmptyState
      icon={<FilePlus2 aria-hidden="true" className="h-8 w-8 text-muted-foreground" />}
      heading={t("emptyDeck")}
      body={t("emptyDeckBody")}
      bodyClassName="mx-auto max-w-md"
      actions={
        <Link href="/cardgroups" className={buttonVariants({ variant: "brand" })}>
          {t("emptyDeckCta")}
        </Link>
      }
    />
  );
}

export function NotStudiedEmpty() {
  const t = useTranslations("Stats");
  return (
    <EmptyState
      icon={<TrendingUp aria-hidden="true" className="h-8 w-8 text-muted-foreground" />}
      heading={t("emptyNotStudied")}
      body={t("emptyNotStudiedBody")}
      bodyClassName="mx-auto max-w-md"
      actions={
        <Link href="/cardgroups" className={buttonVariants({ variant: "brand" })}>
          {t("emptyStartStudying")}
        </Link>
      }
    />
  );
}

// Small type keeps this reassurance understated.
export function StrugglingEmpty() {
  const t = useTranslations("Stats");
  return (
    <EmptyState
      className="justify-center"
      icon={<CircleCheck aria-hidden="true" className="h-8 w-8 text-muted-foreground" />}
      heading={t("strugglingEmpty")}
      headingClassName="text-sm"
      body={t("strugglingEmptyBody")}
      bodyClassName="mt-1 mx-auto max-w-xs text-xs"
    />
  );
}
