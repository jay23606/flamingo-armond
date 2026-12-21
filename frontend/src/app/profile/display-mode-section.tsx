"use client";

import { useMutation } from "@apollo/client/react";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { ErrorBanner } from "@/components/ui/error-banner";
import type { LearnDisplayMode } from "@/generated/graphql";
import { mutationAuthBanner } from "@/lib/apollo/errors";
import { liftGraphQLCodes } from "@/lib/apollo/graphql-errors";
import { cn } from "@/lib/utils";
import { UpdateLearnDisplayModeMutation } from "./mutations";

const MODES: readonly LearnDisplayMode[] = ["FLIP_TO_REVEAL", "ALWAYS_VISIBLE"];

// Apollo v3 can fail to roll back optimistic writes on UNAUTHENTICATED errors.
export function DisplayModeSection({ initialMode }: { initialMode: LearnDisplayMode }) {
  const t = useTranslations("Profile");
  const tCommon = useTranslations("Common");
  const [mode, setMode] = useState<LearnDisplayMode>(initialMode);
  const [saveError, setSaveError] = useState<string | null>(null);
  const [updateMode, { loading }] = useMutation(UpdateLearnDisplayModeMutation);

  const label: Record<LearnDisplayMode, string> = {
    FLIP_TO_REVEAL: t("flipToReveal"),
    ALWAYS_VISIBLE: t("alwaysVisible"),
  };

  async function handleSelect(next: LearnDisplayMode) {
    if (next === mode || loading) return;
    const previous = mode;
    setSaveError(null);
    setMode(next);
    try {
      await updateMode({ variables: { mode: next } });
    } catch (err) {
      setMode(previous);
      setSaveError(
        mutationAuthBanner(err, {
          forbidden: tCommon("forbidden"),
          unauthenticated: t("sessionExpired"),
          fallback: tCommon("somethingWentWrong"),
        }),
      );
      console.warn("[profile] updateLearnDisplayMode rejected", { codes: liftGraphQLCodes(err) });
    }
  }

  return (
    <fieldset className="flex flex-col gap-2 border-0 p-0">
      <legend className="mb-2 text-sm font-medium leading-none">{t("displayMode")}</legend>
      <div className="inline-flex w-full max-w-xs rounded-md border p-1 sm:w-auto">
        {MODES.map((option) => {
          const active = option === mode;
          return (
            <button
              key={option}
              type="button"
              data-testid={`display-mode-${option === "FLIP_TO_REVEAL" ? "flip-to-reveal" : "always-visible"}`}
              aria-pressed={active}
              disabled={loading}
              onClick={() => handleSelect(option)}
              className={cn(
                "flex-1 rounded-sm px-3 py-1.5 text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50",
                active
                  ? "bg-brand-primary text-brand-primary-foreground"
                  : "text-muted-foreground hover:bg-muted",
              )}
            >
              {label[option]}
            </button>
          );
        })}
      </div>
      {saveError ? <ErrorBanner data-testid="display-mode-error">{saveError}</ErrorBanner> : null}
    </fieldset>
  );
}
