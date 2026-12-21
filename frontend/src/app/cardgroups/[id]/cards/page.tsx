import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { cardgroupEditPath } from "@/lib/routes";

// This route is private to each user.
export const metadata: Metadata = { robots: { index: false, follow: false } };

type Props = { params: Promise<{ id: string }> };

export default async function CardsPage({ params }: Props) {
  const { id } = await params;
  redirect(cardgroupEditPath(id));
}
