"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useTranslations } from "next-intl";

type Props = { className?: string };

export function HeaderSignInLink({ className }: Props) {
  const t = useTranslations("Nav");
  const pathname = usePathname();
  if (pathname === "/login") return null;
  return (
    <Link href="/login" className={className}>
      {t("signIn")}
    </Link>
  );
}
