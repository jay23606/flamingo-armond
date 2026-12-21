"use client";

import { MoreHorizontal, Pencil, Trash2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { CardgroupRenameForm } from "@/app/cardgroups/[id]/edit/_components/cardgroup-rename-form";
import { useDeleteCardgroup } from "@/app/cardgroups/use-delete-cardgroup";
import { DetailPageHeader } from "@/components/nav/detail-page-header";
import { Button } from "@/components/ui/button";
import { ConfirmDestructiveDialog } from "@/components/ui/confirm-destructive-dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { FormSheet } from "@/components/ui/form-sheet";

type Props = {
  cardgroup: { id: string; name: string };
  totalCount: number;
};

export function CardgroupHeader({ cardgroup, totalCount }: Props) {
  const router = useRouter();
  const [renameOpen, setRenameOpen] = useState(false);
  const [renaming, setRenaming] = useState(false);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);

  const { deleteCardgroup } = useDeleteCardgroup();

  const t = useTranslations("Cardgroups");
  const tCommon = useTranslations("Common");

  function handleDelete() {
    deleteCardgroup(cardgroup);
    setDeleteDialogOpen(false);
    router.push("/cardgroups");
  }

  const actions = (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" aria-label={t("cardgroupOptions")}>
          <MoreHorizontal className="h-4 w-4" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuItem
          onSelect={() => setRenameOpen(true)}
          className="gap-2"
          data-testid="cardgroup-rename-menuitem"
        >
          <Pencil className="h-4 w-4" />
          {t("rename")}
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem
          onSelect={() => setDeleteDialogOpen(true)}
          className="gap-2 text-destructive focus:text-destructive"
        >
          <Trash2 className="h-4 w-4" />
          {t("deleteCardgroupTitle")}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );

  return (
    <>
      <DetailPageHeader
        backHref="/cardgroups"
        backLabel={t("backLink")}
        title={cardgroup.name}
        meta={
          <p className="text-sm text-muted-foreground">{t("cardsCount", { count: totalCount })}</p>
        }
        actions={actions}
      />

      <FormSheet
        open={renameOpen}
        onOpenChange={setRenameOpen}
        title={t("renameCardgroupTitle")}
        confirmOnDismiss={false}
        submitting={renaming}
        size="sm"
      >
        <CardgroupRenameForm
          cardgroup={cardgroup}
          onSaved={() => {
            setRenaming(false);
            setRenameOpen(false);
          }}
          onSubmittingChange={setRenaming}
        />
      </FormSheet>

      <ConfirmDestructiveDialog
        open={deleteDialogOpen}
        onOpenChange={setDeleteDialogOpen}
        title={t("deleteCardgroupTitle")}
        description={t("deleteCardgroupDesc", { name: cardgroup.name })}
        confirmLabel={tCommon("delete")}
        onConfirm={handleDelete}
      />
    </>
  );
}
