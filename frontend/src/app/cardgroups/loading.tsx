import { CardgroupsSkeleton } from "./_components/cardgroups-skeleton";

// Sharing the skeleton keeps the layout consistent across navigation and streaming.
export default function Loading() {
  return <CardgroupsSkeleton />;
}
