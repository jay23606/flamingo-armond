"use client";

import { LogOut } from "lucide-react";
import { useTranslations } from "next-intl";
import { Button } from "@/components/ui/button";
import { useLogout } from "./use-logout";

export function LogoutButton() {
  const t = useTranslations("Nav");
  const logout = useLogout();

  return (
    <Button
      onClick={logout}
      type="button"
      variant="ghost"
      size="sm"
      className="w-full justify-start gap-3 font-normal text-foreground/70 hover:text-foreground"
    >
      <LogOut aria-hidden="true" />
      {t("logout")}
    </Button>
  );
}
