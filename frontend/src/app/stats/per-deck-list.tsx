"use client";

import { useFormatter, useTranslations } from "next-intl";
import { ProgressMeter } from "@/components/ui/progress-meter";
import type { MyLearningStatsQuery } from "@/generated/graphql";

type Decks = MyLearningStatsQuery["myLearningStats"]["decks"];

// The backend counts learned and mature cards separately without overlap.
// A deletion between the FSRS and deck total reads can make acquired exceed totalCards.
export function PerDeckList({ decks }: { decks: Decks }) {
  const t = useTranslations("Stats");
  const format = useFormatter();

  return (
    <section className="rounded-xl border bg-card p-4 text-card-foreground shadow-sm">
      <h2 className="text-sm font-semibold">{t("perDeckHeading")}</h2>
      <ul className="mt-4 flex flex-col gap-4">
        {decks.map((deck) => {
          const acquired = deck.learnedCards + deck.matureCards;
          const share = deck.totalCards > 0 ? Math.min(1, acquired / deck.totalCards) : 0;
          const displayAcquired = Math.min(acquired, deck.totalCards);
          return (
            <li key={deck.cardgroup.id} className="flex flex-col gap-1.5">
              <div className="flex items-baseline justify-between gap-2">
                <span className="truncate text-sm font-medium">{deck.cardgroup.name}</span>
                <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
                  {format.number(share, { style: "percent", maximumFractionDigits: 0 })}
                </span>
              </div>
              <ProgressMeter
                value={displayAcquired}
                max={deck.totalCards}
                label={deck.cardgroup.name}
              />
              <span className="text-xs text-muted-foreground tabular-nums">
                {t("perDeckAcquiredOfTotal", { acquired: displayAcquired, total: deck.totalCards })}
              </span>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
