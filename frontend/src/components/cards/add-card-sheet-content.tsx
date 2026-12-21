"use client";

import { Check } from "lucide-react";
import { useTranslations } from "next-intl";
import { CardForm } from "@/components/cardgroups/card-form";
import { useFormSheetClose } from "@/components/ui/form-sheet";
import type { ValidationError } from "@/lib/apollo/mutation-outcome";

export function AddCardSheetContent({
  idPrefix,
  submit,
  submitting,
  error,
  validationError,
  onDirtyChange,
  addedCount,
}: {
  idPrefix: string;
  submit: (values: { front: string; back: string }) => Promise<void>;
  submitting: boolean;
  error: unknown;
  validationError: ValidationError | null;
  onDirtyChange: (dirty: boolean) => void;
  addedCount?: number;
}) {
  const close = useFormSheetClose();
  const t = useTranslations("Cards");

  return (
    <div className="space-y-3">
      {addedCount !== undefined && addedCount > 0 ? (
        <p
          className="flex items-center gap-1.5 text-sm text-success"
          data-testid="add-card-added-count"
        >
          <Check aria-hidden="true" className="h-4 w-4" />
          {t("addedCount", { count: addedCount })}
        </p>
      ) : null}
      <CardForm
        mode="create"
        idPrefix={idPrefix}
        defaultValues={{ front: "", back: "" }}
        submit={submit}
        submitting={submitting}
        error={error}
        validationError={validationError}
        onCancel={close}
        onDirtyChange={onDirtyChange}
      />
    </div>
  );
}
