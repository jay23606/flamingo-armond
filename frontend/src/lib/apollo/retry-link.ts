import { RetryLink } from "@apollo/client/link/retry";
import { getMainDefinition } from "@apollo/client/utilities";

// Mutations have no idempotency key, so retrying after a lost response could apply the write twice.
export function makeRetryLink() {
  return new RetryLink({
    delay: { initial: 300, max: 3000, jitter: true },
    attempts: {
      max: 3,
      retryIf: (error, operation) => {
        if (error == null) return false;
        const definition = getMainDefinition(operation.query);
        return definition.kind === "OperationDefinition" && definition.operation === "query";
      },
    },
  });
}
