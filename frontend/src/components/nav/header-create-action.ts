import { learnPath, newCardPath } from "@/lib/routes";
import { safeDecodePathSegment } from "@/lib/safe-decode-path-segment";

const CARDGROUP_EDIT_RE = /^\/cardgroups\/([^/]+)\/edit(\/|$)/;
const LEARN_RE = /^\/learn\/([^/]+)(\/|$)/;
const MASTER_EDIT_RE = /^\/admin\/masters\/([^/]+)\/edit(\/|$)/;

export type HeaderCreateAction =
  | { kind: "cardgroup"; label: "Add new cardgroup"; href: "/cardgroups/new" }
  | {
      kind: "card-with-group";
      href: string;
      label: "Add new card";
      /** Use `href` for navigation to avoid interpolating an unencoded cardgroup ID into a URL. */
      cardgroupId: string;
    }
  | { kind: "role"; label: "Add new role" }
  | { kind: "master"; label: "Add new master" }
  | {
      kind: "deck-add-menu";
      deck:
        | { kind: "master"; masterId: string }
        | { kind: "cardgroup"; cardgroupId: string; addCardHref: string };
    };

export type DeckAddMenu = Extract<HeaderCreateAction, { kind: "deck-add-menu" }>;

function cardWithGroupFromLearn(
  rawId: string,
): Extract<HeaderCreateAction, { kind: "card-with-group" }> {
  return {
    kind: "card-with-group",
    href: newCardPath({ cardgroupId: rawId, returnTo: learnPath(rawId) }),
    label: "Add new card",
    cardgroupId: rawId,
  };
}

export function resolveHeaderCreateAction(pathname: string): HeaderCreateAction | null {
  if (pathname === "/cardgroups") {
    return { kind: "cardgroup", label: "Add new cardgroup", href: "/cardgroups/new" };
  }

  const editMatch = CARDGROUP_EDIT_RE.exec(pathname);
  if (editMatch) {
    const rawId = safeDecodePathSegment(editMatch[1] as string);
    if (rawId === null) return null;
    return {
      kind: "deck-add-menu",
      deck: {
        kind: "cardgroup",
        cardgroupId: rawId,
        addCardHref: newCardPath({ cardgroupId: rawId }),
      },
    };
  }

  const learnMatch = LEARN_RE.exec(pathname);
  if (learnMatch) {
    const rawId = safeDecodePathSegment(learnMatch[1] as string);
    if (rawId === null) return null;
    return cardWithGroupFromLearn(rawId);
  }

  if (pathname === "/admin/roles") {
    return { kind: "role", label: "Add new role" };
  }

  if (pathname === "/admin/masters") {
    return { kind: "master", label: "Add new master" };
  }

  const masterEditMatch = MASTER_EDIT_RE.exec(pathname);
  if (masterEditMatch) {
    const rawId = safeDecodePathSegment(masterEditMatch[1] as string);
    if (rawId === null) return null;
    return { kind: "deck-add-menu", deck: { kind: "master", masterId: rawId } };
  }

  return null;
}
