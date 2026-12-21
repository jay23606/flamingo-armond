import { vi } from "vitest";

export type ApolloMockLeakSpyOptions = {
  // Some tests intentionally leave other queries unmatched.
  operationNames?: string[];
  silent?: boolean;
};

export type ApolloMockLeakSpyResult = {
  teardown: () => void;
  assertNoLeaks: () => void;
  getLeakedCalls: () => unknown[][];
};

export function installApolloMockLeakSpy(
  options: ApolloMockLeakSpyOptions = {},
): ApolloMockLeakSpyResult {
  const { operationNames, silent = true } = options;
  const originalWarn = console.warn;
  const spy = vi.spyOn(console, "warn").mockImplementation((...args: unknown[]) => {
    if (!silent) {
      originalWarn.apply(console, args as Parameters<typeof console.warn>);
    }
  });

  const matchesOperation = (args: unknown[]): boolean => {
    if (!operationNames || operationNames.length === 0) return true;
    return args.some((a) => typeof a === "string" && operationNames.some((op) => a.includes(op)));
  };

  const isLeak = (args: unknown[]): boolean =>
    args.some(
      (a) => typeof a === "string" && a.includes("No more mocked responses for the query"),
    ) && matchesOperation(args);

  const getLeakedCalls = (): unknown[][] =>
    spy.mock.calls.filter((args) => isLeak(args as unknown[])) as unknown[][];

  const assertNoLeaks = (): void => {
    const leaks = getLeakedCalls();
    if (leaks.length > 0) {
      const formatted = leaks
        .map((args) => args.map((a) => (typeof a === "string" ? a : JSON.stringify(a))).join(" "))
        .join("\n");
      throw new Error(
        `Apollo MockedProvider emitted ${leaks.length} unmatched-mock warning(s):\n${formatted}`,
      );
    }
  };

  const teardown = (): void => {
    spy.mockRestore();
  };

  return { teardown, assertNoLeaks, getLeakedCalls };
}
