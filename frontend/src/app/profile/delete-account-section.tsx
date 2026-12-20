"use client";

import { useMutation } from "@apollo/client/react";
import { Trash2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { ConfirmDestructiveDialog } from "@/components/ui/confirm-destructive-dialog";
import { Input } from "@/components/ui/input";
import { mutationAuthBanner } from "@/lib/apollo/errors";
import { liftGraphQLCodes } from "@/lib/apollo/graphql-errors";
import { createSupabaseBrowserClient } from "@/lib/supabase/client";
import { DeleteMyAccountMutation } from "./mutations";

export function DeleteAccountSection() {
  const t = useTranslations("Profile");
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [confirmInput, setConfirmInput] = useState("");
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState("");
  const [runDelete] = useMutation(DeleteMyAccountMutation);

  const confirmPhrase = t("deleteAccountConfirmPhrase");
  const confirmed = confirmInput.trim() === confirmPhrase;

  function handleOpenChange(next: boolean) {
    setOpen(next);
    if (!next) {
      setConfirmInput("");
      setDeleteError("");
    }
  }

  async function handleConfirmDelete() {
    if (!confirmed || deleting) return;
    setDeleteError("");
    setDeleting(true);
    try {
      const result = await runDelete();
      if (!result.data?.deleteMyAccount) {
        setDeleteError(t("deleteAccountFailed"));
        setDeleting(false);
        return;
      }
      // A failed sign-out cannot undo deletion. If the cookie survives, /login routes
      // through /auth/verify-session, which signs out the rejected account.
      const supabase = createSupabaseBrowserClient();
      const { error } = await supabase.auth.signOut();
      if (error) {
        // Supabase auth messages may identify users (see .claude/rules/frontend-rsc-error-handling.md).
        console.warn("[profile] signOut after deleteMyAccount failed", {
          name: error instanceof Error ? error.name : "unknown",
        });
      }
      router.replace("/login");
      router.refresh();
      // Navigation unmounts this component.
    } catch (err) {
      console.warn("[profile] deleteMyAccount rejected", { codes: liftGraphQLCodes(err) });
      setDeleteError(
        mutationAuthBanner(err, {
          forbidden: t("deleteAccountForbidden"),
          unauthenticated: t("deleteAccountSessionExpired"),
          fallback: t("deleteAccountFailed"),
        }),
      );
      setDeleting(false);
    }
  }

  return (
    <section
      className="space-y-4 border-t border-destructive/30 pt-6"
      aria-labelledby="profile-danger-zone-heading"
    >
      <div>
        <h2 id="profile-danger-zone-heading" className="text-xl font-semibold text-destructive">
          {t("dangerZoneHeading")}
        </h2>
        <p className="text-sm text-muted-foreground">{t("dangerZoneDescription")}</p>
      </div>

      <ConfirmDestructiveDialog
        open={open}
        onOpenChange={handleOpenChange}
        title={t("deleteAccountDialogTitle")}
        description={t("deleteAccountDialogDescription")}
        confirmLabel={deleting ? t("deleteAccountDeleting") : t("deleteAccountConfirmButton")}
        pending={deleting}
        confirmDisabled={!confirmed}
        onConfirm={handleConfirmDelete}
        error={deleteError}
        testIds={{ confirm: "delete-account-confirm", error: "delete-account-error" }}
        trigger={
          <Button type="button" variant="destructiveOutline" data-testid="delete-account-trigger">
            <Trash2 aria-hidden="true" className="h-4 w-4" />
            {t("deleteAccountButton")}
          </Button>
        }
      >
        <div className="space-y-2">
          <label htmlFor="delete-account-confirm" className="block text-sm">
            {t("deleteAccountTypeToConfirm", { phrase: confirmPhrase })}
          </label>
          <Input
            id="delete-account-confirm"
            type="text"
            value={confirmInput}
            onChange={(event) => setConfirmInput(event.target.value)}
            placeholder={confirmPhrase}
            autoComplete="off"
            data-testid="delete-account-confirm-input"
            aria-label={t("deleteAccountConfirmInputLabel")}
          />
        </div>
      </ConfirmDestructiveDialog>
    </section>
  );
}
