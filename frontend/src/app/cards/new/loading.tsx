import { getTranslations } from "next-intl/server";
import { CardsNewSkeleton } from "./_components/cards-new-skeleton";

// Match the page layout and locale to avoid layout shifts and a flash of English.
export default async function Loading() {
  const t = await getTranslations("Cards");
  return (
    <main className="p-8">
      <h1 className="mb-6 text-2xl font-semibold">{t("newCardTitle")}</h1>
      <CardsNewSkeleton />
    </main>
  );
}
