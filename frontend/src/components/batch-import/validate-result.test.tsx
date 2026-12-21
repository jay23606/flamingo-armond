// @vitest-environment happy-dom
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { type ComponentProps, useState } from "react";
import { describe, expect, it, vi } from "vitest";

// The render-count probe relies on one useTranslations call per ValidateResult render.
const intlProbe = vi.hoisted(() => ({ calls: 0 }));
vi.mock("next-intl", async (importOriginal) => {
  const actual = await importOriginal<typeof import("next-intl")>();
  return {
    ...actual,
    useTranslations: (...args: Parameters<typeof actual.useTranslations>) => {
      intlProbe.calls += 1;
      return actual.useTranslations(...args);
    },
  };
});

import { renderWithIntl } from "@/test/render-with-intl";
import { ValidateResult } from "./validate-result";

function Harness({
  resultA,
  resultB,
}: {
  resultA: ComponentProps<typeof ValidateResult>["result"];
  resultB: ComponentProps<typeof ValidateResult>["result"];
}) {
  const [tick, setTick] = useState(0);
  const [useB, setUseB] = useState(false);
  return (
    <>
      <button type="button" data-testid="bump" onClick={() => setTick((t) => t + 1)}>
        {tick}
      </button>
      <button type="button" data-testid="swap" onClick={() => setUseB(true)}>
        swap
      </button>
      <ValidateResult result={useB ? resultB : resultA} />
    </>
  );
}

describe("BatchImportWizard result-table memoization", () => {
  it("does not re-render the preview when unrelated parent state changes", async () => {
    const user = userEvent.setup();
    const resultA = {
      __typename: "CardImportValidationResult" as const,
      valid: true,
      parsedCards: [
        { __typename: "ParsedCard" as const, front: "apple", back: "red fruit", line: 1 },
      ],
      errors: [],
    };
    const resultB = {
      __typename: "CardImportValidationResult" as const,
      valid: true,
      parsedCards: [
        { __typename: "ParsedCard" as const, front: "banana", back: "yellow fruit", line: 1 },
      ],
      errors: [],
    };

    intlProbe.calls = 0;
    renderWithIntl(<Harness resultA={resultA} resultB={resultB} />);
    const baseline = intlProbe.calls;
    expect(baseline).toBeGreaterThan(0);

    await user.click(screen.getByTestId("bump"));
    expect(intlProbe.calls).toBe(baseline);

    await user.click(screen.getByTestId("swap"));
    await waitFor(() => expect(intlProbe.calls).toBeGreaterThan(baseline));
  });
});
