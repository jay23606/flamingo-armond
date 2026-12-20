// @vitest-environment happy-dom
import { screen } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it, vi } from "vitest";
import type { SwipeableRowHandle } from "@/components/cardgroups/swipeable-row";
import { renderWithIntl } from "@/test/render-with-intl";

// Mock SwipeableRow to avoid gesture library dependencies.
vi.mock("@/components/cardgroups/swipeable-row", async () => {
  const { forwardRef } = await import("react");
  return {
    SwipeableRow: forwardRef(function SwipeableRowMock(
      {
        children,
        disabled,
      }: {
        children: React.ReactNode;
        disabled?: boolean;
        onDelete: () => void;
        ariaLabel: string | null;
      },
      _ref: React.Ref<{ close(): void }>,
    ) {
      return (
        <div data-testid="swipeable-row-mock" data-disabled={disabled ? "true" : "false"}>
          {children}
        </div>
      );
    }),
  };
});

import { CardRow } from "./card-row";

const CARD = { id: "c-1", front: "Hello", back: "Hola" };

function renderCardRow(overrides: Partial<React.ComponentProps<typeof CardRow>> = {}) {
  const rowRef = createRef<SwipeableRowHandle | null>();
  renderWithIntl(
    <CardRow
      card={CARD}
      rowRef={rowRef}
      selected={false}
      disabled={false}
      onSelectToggle={vi.fn()}
      onEdit={vi.fn()}
      onDelete={vi.fn()}
      {...overrides}
    />,
  );
}

describe("<CardRow>", () => {
  it("stretches the edit target across the whole row on mobile, but not on desktop", () => {
    renderCardRow();

    const cls = screen.getByTestId(`card-edit-target-${CARD.id}`).className;
    expect(cls).toContain("after:absolute");
    expect(cls).toContain("after:inset-0");
    expect(cls).toContain("after:content-['']");
    expect(cls).toContain("sm:after:content-none");
  });

  it("keeps the checkbox and Delete controls above the mobile overlay (z-10)", () => {
    renderCardRow();

    const checkboxWrapper = screen.getByTestId(`card-select-${CARD.id}`).parentElement;
    expect(checkboxWrapper?.className).toContain("z-10");

    const deleteWrapper = screen.getByTestId(`card-delete-${CARD.id}`).parentElement;
    expect(deleteWrapper?.className).toContain("z-10");
  });

  it("lets a mobile row tap fall through the Delete wrapper to the edit overlay", () => {
    // The DOM test environment cannot model pointer-events hit-testing, so assert the classes.
    renderCardRow();

    const deleteWrapper = screen.getByTestId(`card-delete-${CARD.id}`).parentElement;
    expect(deleteWrapper?.className).toContain("pointer-events-none");
    expect(deleteWrapper?.className).toContain("sm:pointer-events-auto");

    const checkboxWrapper = screen.getByTestId(`card-select-${CARD.id}`).parentElement;
    expect(checkboxWrapper?.className).not.toContain("pointer-events-none");
  });

  it("wraps the row content in SwipeableRow", () => {
    renderCardRow();

    expect(screen.getByTestId("swipeable-row-mock")).toBeInTheDocument();
  });

  it("passes disabled=true to SwipeableRow when selection mode is active", () => {
    renderCardRow({ disabled: true });

    expect(screen.getByTestId("swipeable-row-mock")).toHaveAttribute("data-disabled", "true");
  });
});
