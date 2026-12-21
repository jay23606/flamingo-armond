"use client";

import { ChevronLeft } from "lucide-react";
import Link from "next/link";
import type { ReactNode } from "react";

type DetailPageHeaderProps = {
  backHref: string;
  backLabel: string;
  title: string;
  meta?: ReactNode;
  actions?: ReactNode;
  status?: ReactNode;
  children?: ReactNode;
};

export function DetailPageHeader({
  backHref,
  backLabel,
  title,
  meta,
  actions,
  status,
  children,
}: DetailPageHeaderProps) {
  return (
    <header className="mb-6">
      {/* The 1fr/auto/1fr grid keeps the meta cluster centered regardless of back/action widths. */}
      <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-2">
        <Link
          href={backHref}
          className="shrink-0 justify-self-start rounded-sm text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <ChevronLeft aria-hidden="true" className="h-5 w-5" />
          <span className="sr-only">{backLabel}</span>
        </Link>
        <div className="justify-self-center">{meta}</div>
        <div className="flex items-center justify-self-end">{actions}</div>
      </div>
      {/* The smaller title-to-status gap groups them apart from the app bar. */}
      <div className="mt-2 flex items-center justify-center">
        <h1 className="min-w-0 truncate text-2xl font-semibold leading-tight">{title}</h1>
      </div>
      {status ? <div className="mt-1 flex items-center justify-center">{status}</div> : null}
      {children}
    </header>
  );
}
