import type { DocumentNode, OperationVariables } from "@apollo/client";
import { useApolloClient } from "@apollo/client/react";
import { useRef } from "react";

export interface UseSeedConnectionCacheInput {
  document: DocumentNode;
  // Mismatched variables split the cache and hide the SSR seed from the first cache-first read.
  variables: OperationVariables;
  data: unknown;
  mode?: "replace" | "fill";
  warnScope?: string;
}

function connectionPayload(data: unknown): unknown {
  if (data == null || typeof data !== "object") return data ?? undefined;
  const values = Object.values(data as Record<string, unknown>);
  return values.length === 1 ? values[0] : data;
}

// A post-render seed would let the first useQuery see an empty cache.
// The synchronous ref guards against React Strict Mode's double-invoke.
// writeQuery is safe during render because it does not synchronously re-render the caller and is idempotent for identical data and keys.
export function useSeedConnectionCache({
  document,
  variables,
  data,
  mode = "replace",
  warnScope,
}: UseSeedConnectionCacheInput): void {
  const apollo = useApolloClient();
  const seededRef = useRef(false);

  if (seededRef.current) return;

  if (connectionPayload(data) == null) {
    if (warnScope) {
      console.warn(
        `[${warnScope}] initialConnection is null — SSR seed skipped; useQuery will fetch fresh`,
      );
    }
    return;
  }

  seededRef.current = true;
  if (mode === "fill") {
    const cached = apollo.readQuery<Record<string, unknown>>({
      query: document,
      variables,
      returnPartialData: true,
    });
    const [field] = Object.keys(data as Record<string, unknown>);
    if (field !== undefined && cached?.[field] != null) return;
  }

  apollo.writeQuery({ query: document, variables, data });
}
