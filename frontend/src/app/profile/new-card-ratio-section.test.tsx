// @vitest-environment happy-dom
import { MockedProvider } from "@apollo/client/testing/react";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import fc from "fast-check";
import { GraphQLError } from "graphql";
import { describe, expect, it, vi } from "vitest";
import { UpdateNewCardRatioDocument } from "@/generated/graphql";
import { renderWithIntl } from "@/test/render-with-intl";
import { NewCardRatioSection } from "./new-card-ratio-section";

// Radix fires both callbacks together, so the real slider cannot isolate onValueChange.
vi.mock("@/components/ui/slider", () => ({
  Slider: ({
    value,
    max,
    onValueChange,
    onValueCommit,
    "aria-valuetext": ariaValueText,
    "aria-describedby": ariaDescribedBy,
  }: {
    value: number[];
    max?: number;
    onValueChange?: (value: number[]) => void;
    onValueCommit?: (value: number[]) => void;
    "aria-valuetext"?: string;
    "aria-describedby"?: string;
  }) => (
    <div data-testid="slider-root" aria-describedby={ariaDescribedBy}>
      <div data-testid="slider-value">{value[0]}</div>
      <div data-testid="slider-max">{max}</div>
      <div data-testid="slider-valuetext">{ariaValueText}</div>
      <button type="button" data-testid="change-70" onClick={() => onValueChange?.([70])}>
        change to 70
      </button>
      <button type="button" data-testid="commit-75" onClick={() => onValueCommit?.([75])}>
        commit 75
      </button>
      <button type="button" data-testid="commit-80" onClick={() => onValueCommit?.([80])}>
        commit 80
      </button>
      <button type="button" data-testid="commit-40" onClick={() => onValueCommit?.([40])}>
        commit 40
      </button>
      <button type="button" data-testid="commit-55" onClick={() => onValueCommit?.([55])}>
        commit 55
      </button>
    </div>
  ),
}));

function makeUpdateRatioMock(
  numerator: number,
  opts: { error?: boolean; onCalled?: () => void } = {},
) {
  return {
    request: {
      query: UpdateNewCardRatioDocument,
      variables: { numerator, denominator: 100 },
    },
    result: () => {
      opts.onCalled?.();
      if (opts.error) {
        return {
          errors: [new GraphQLError("not signed in", { extensions: { code: "UNAUTHENTICATED" } })],
        };
      }
      return {
        data: {
          updateNewCardRatio: {
            __typename: "User" as const,
            id: "user-1",
            newCardRatio: {
              __typename: "NewCardRatio" as const,
              numerator,
              denominator: 100,
            },
          },
        },
      };
    },
  };
}

// Anchor the patterns to exclude aria-valuetext.
function readRenderedLabel(pattern: RegExp): number {
  return Number((screen.getByText(pattern).textContent ?? "").replace(/[^\d.]/g, ""));
}

describe("<NewCardRatioSection>", () => {
  it("derives the initial percent from initialRatio ({4,5} -> 80)", () => {
    renderWithIntl(
      <MockedProvider mocks={[]}>
        <NewCardRatioSection initialRatio={{ numerator: 4, denominator: 5 }} />
      </MockedProvider>,
    );

    expect(screen.getByTestId("slider-value")).toHaveTextContent("80");
    expect(screen.getByText("New 80%")).toBeInTheDocument();
    expect(screen.getByText("Review 20%")).toBeInTheDocument();
    expect(screen.getByTestId("slider-valuetext")).toHaveTextContent("New 80%, review 20%");
    expect(screen.queryByTestId("new-card-ratio-custom-notice")).not.toBeInTheDocument();
    expect(screen.getByTestId("slider-root")).not.toHaveAttribute("aria-describedby");
  });

  it("renders 5% and 80% as the slider range end labels and passes max=80", () => {
    renderWithIntl(
      <MockedProvider mocks={[]}>
        <NewCardRatioSection initialRatio={{ numerator: 11, denominator: 20 }} />
      </MockedProvider>,
    );

    expect(screen.getByText("5%")).toBeInTheDocument();
    expect(screen.getByText("80%")).toBeInTheDocument();
    expect(screen.getByTestId("slider-max")).toHaveTextContent("80");
  });

  it("reports any stored ratio exactly and discloses when the control cannot show it (property)", () => {
    const ratios = fc
      .integer({ min: 1, max: 100 })
      .chain((denominator) =>
        fc.integer({ min: 0, max: denominator }).map((numerator) => ({ numerator, denominator })),
      );

    fc.assert(
      fc.property(ratios, (ratio) => {
        const { unmount } = renderWithIntl(
          <MockedProvider mocks={[]}>
            <NewCardRatioSection initialRatio={ratio} />
          </MockedProvider>,
        );
        try {
          const newPercent = readRenderedLabel(/^New [\d.]+%$/);
          const reviewPercent = readRenderedLabel(/^Review [\d.]+%$/);
          const { numerator, denominator } = ratio;
          expect(newPercent).toBe(
            Math.floor((2000 * numerator + denominator) / (2 * denominator)) / 10,
          );
          expect(newPercent + reviewPercent).toBe(100);
          const position = Number(screen.getByTestId("slider-value").textContent);
          const notice = screen.queryByTestId("new-card-ratio-custom-notice");
          const needsNotice = 100 * ratio.numerator !== position * ratio.denominator;
          expect(notice !== null).toBe(needsNotice);
        } finally {
          unmount();
        }
      }),
      {
        examples: [
          [{ numerator: 11, denominator: 20 }],
          [{ numerator: 1, denominator: 16 }],
          [{ numerator: 17, denominator: 20 }],
        ],
      },
    );
  });

  it("shows an off-grid stored ratio ({33,100}) exactly and discloses the overwrite", () => {
    // The API accepts reduced fractions that fall between slider steps.
    renderWithIntl(
      <MockedProvider mocks={[]}>
        <NewCardRatioSection initialRatio={{ numerator: 33, denominator: 100 }} />
      </MockedProvider>,
    );

    expect(screen.getByText("New 33%")).toBeInTheDocument();
    expect(screen.getByText("Review 67%")).toBeInTheDocument();
    expect(screen.getByTestId("slider-value")).toHaveTextContent("35");

    const notice = screen.getByTestId("new-card-ratio-custom-notice");
    expect(notice).toHaveTextContent("A custom ratio (33%) is set via the API.");

    expect(screen.getByTestId("slider-valuetext")).toHaveTextContent("New 35%, review 65%");
    expect(notice.id).not.toBe("");
    expect(screen.getByTestId("slider-root")).toHaveAttribute("aria-describedby", notice.id);
  });

  it("shows the custom notice for an on-grid share above the 80% cap ({17,20} = 85%)", () => {
    renderWithIntl(
      <MockedProvider mocks={[]}>
        <NewCardRatioSection initialRatio={{ numerator: 17, denominator: 20 }} />
      </MockedProvider>,
    );

    expect(screen.getByText("New 85%")).toBeInTheDocument();
    expect(screen.getByText("Review 15%")).toBeInTheDocument();
    expect(screen.getByTestId("slider-value").textContent).toBe("80");

    const notice = screen.getByTestId("new-card-ratio-custom-notice");
    expect(notice).toHaveTextContent("A custom ratio (85%) is set via the API.");
    expect(screen.getByTestId("slider-root")).toHaveAttribute("aria-describedby", notice.id);
  });

  it("shows the dragged grid value while the slider is moving, off-grid stored value or not", async () => {
    const user = userEvent.setup();

    renderWithIntl(
      <MockedProvider mocks={[]}>
        <NewCardRatioSection initialRatio={{ numerator: 33, denominator: 100 }} />
      </MockedProvider>,
    );

    await user.click(screen.getByTestId("change-70"));

    expect(screen.getByText("New 70%")).toBeInTheDocument();
    expect(screen.getByText("Review 30%")).toBeInTheDocument();
    expect(screen.getByTestId("new-card-ratio-custom-notice")).toBeInTheDocument();
  });

  it("drops the off-grid notice once a commit replaces the stored ratio", async () => {
    const user = userEvent.setup();
    const onCalled = vi.fn();

    renderWithIntl(
      <MockedProvider mocks={[makeUpdateRatioMock(40, { onCalled })]}>
        <NewCardRatioSection initialRatio={{ numerator: 33, denominator: 100 }} />
      </MockedProvider>,
    );

    await user.click(screen.getByTestId("commit-40"));
    await waitFor(() => expect(onCalled).toHaveBeenCalledTimes(1));

    await waitFor(() => expect(screen.getByText("New 40%")).toBeInTheDocument());
    expect(screen.getByText("Review 60%")).toBeInTheDocument();
    expect(screen.queryByTestId("new-card-ratio-custom-notice")).not.toBeInTheDocument();
  });

  it("onValueChange updates the label but fires no mutation", async () => {
    const user = userEvent.setup();
    const called70 = vi.fn();
    const called40 = vi.fn();

    renderWithIntl(
      <MockedProvider
        mocks={[
          makeUpdateRatioMock(70, { onCalled: called70 }),
          makeUpdateRatioMock(40, { onCalled: called40 }),
        ]}
      >
        <NewCardRatioSection initialRatio={{ numerator: 4, denominator: 5 }} />
      </MockedProvider>,
    );

    await user.click(screen.getByTestId("change-70"));

    expect(screen.getByText("New 70%")).toBeInTheDocument();
    expect(screen.getByText("Review 30%")).toBeInTheDocument();
    expect(screen.getByTestId("slider-valuetext")).toHaveTextContent("New 70%, review 30%");

    await user.click(screen.getByTestId("commit-40"));
    await waitFor(() => expect(called40).toHaveBeenCalledTimes(1));
    expect(called70).not.toHaveBeenCalled();
  });

  it("fires no mutation when a commit re-selects the stored ratio ({11,20} -> 55)", async () => {
    const user = userEvent.setup();
    const called55 = vi.fn();
    const called40 = vi.fn();

    // The 55/100 mock makes a redundant save observable.
    // Waiting for the 40% save avoids checking for a redundant 55% save too early.
    renderWithIntl(
      <MockedProvider
        mocks={[
          makeUpdateRatioMock(55, { onCalled: called55 }),
          makeUpdateRatioMock(40, { onCalled: called40 }),
        ]}
      >
        <NewCardRatioSection initialRatio={{ numerator: 11, denominator: 20 }} />
      </MockedProvider>,
    );

    await user.click(screen.getByTestId("commit-55"));
    expect(screen.getByText("New 55%")).toBeInTheDocument();
    expect(screen.getByText("Review 45%")).toBeInTheDocument();

    await user.click(screen.getByTestId("commit-40"));
    await waitFor(() => expect(called40).toHaveBeenCalledTimes(1));

    expect(called55).not.toHaveBeenCalled();
  });

  it("onValueCommit at the maximum fires updateNewCardRatio with { numerator: 80, denominator: 100 }", async () => {
    const user = userEvent.setup();
    const onCalled = vi.fn();

    renderWithIntl(
      <MockedProvider mocks={[makeUpdateRatioMock(80, { onCalled })]}>
        <NewCardRatioSection initialRatio={{ numerator: 3, denominator: 4 }} />
      </MockedProvider>,
    );

    await user.click(screen.getByTestId("commit-80"));

    await waitFor(() => expect(onCalled).toHaveBeenCalledTimes(1));
  });

  it("rolls the label back to the last committed value and shows the banner when a commit fails", async () => {
    const consoleWarnSpy = vi.spyOn(console, "warn").mockImplementation(() => {});
    const user = userEvent.setup();
    const okCalled = vi.fn();
    const mocks = [
      makeUpdateRatioMock(75, { onCalled: okCalled }),
      makeUpdateRatioMock(80, { error: true }),
    ];

    renderWithIntl(
      <MockedProvider mocks={mocks}>
        <NewCardRatioSection initialRatio={{ numerator: 11, denominator: 20 }} />
      </MockedProvider>,
    );

    await user.click(screen.getByTestId("commit-75"));
    await waitFor(() => expect(okCalled).toHaveBeenCalledTimes(1));
    await new Promise((resolve) => setTimeout(resolve, 0));
    await waitFor(() => expect(screen.getByTestId("slider-value")).toHaveTextContent("75"));

    await user.click(screen.getByTestId("commit-80"));

    const alert = await screen.findByRole("alert");
    expect(alert).toBe(screen.getByTestId("new-card-ratio-error"));
    expect(alert).toHaveTextContent(/.+/);

    await waitFor(() => expect(screen.getByTestId("slider-value")).toHaveTextContent("75"));

    expect(consoleWarnSpy).toHaveBeenCalledWith(
      "[profile] updateNewCardRatio rejected",
      expect.objectContaining({ codes: expect.arrayContaining(["UNAUTHENTICATED"]) }),
    );
    consoleWarnSpy.mockRestore();
  });
});
