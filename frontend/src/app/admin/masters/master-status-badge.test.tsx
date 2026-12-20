// @vitest-environment happy-dom

import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { renderWithIntl } from "@/test/render-with-intl";
import { MasterStatusBadge } from "./master-status-badge";

describe("MasterStatusBadge", () => {
  it("published: renders the Published label", () => {
    renderWithIntl(<MasterStatusBadge published data-testid="status" />);
    const badge = screen.getByTestId("status");
    expect(badge).toHaveTextContent("Published");
  });

  it("draft: renders the Draft label", () => {
    renderWithIntl(<MasterStatusBadge published={false} data-testid="status" />);
    const badge = screen.getByTestId("status");
    expect(badge).toHaveTextContent("Draft");
  });

  it("carries role=status so the publish state is announced", () => {
    renderWithIntl(<MasterStatusBadge published={false} data-testid="status" />);
    expect(screen.getByTestId("status")).toHaveAttribute("role", "status");
  });
});
