// @vitest-environment happy-dom
import { render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

const mockUsePathname = vi.fn<() => string>();
vi.mock("next/navigation", () => ({
  usePathname: () => mockUsePathname(),
}));

vi.mock("@/components/nav/app-shell", () => ({
  AppShell: ({
    user,
    isAdmin,
    children,
  }: {
    user: { email: string | null } | null;
    isAdmin: boolean;
    children: React.ReactNode;
  }) => (
    <div data-testid="app-shell" data-email={user?.email ?? ""} data-is-admin={String(isAdmin)}>
      {children}
    </div>
  ),
}));

vi.mock("@/components/ui/sonner", () => ({ Toaster: () => <div data-testid="toaster" /> }));

vi.mock("./pwa/apple-install-hint", () => ({
  AppleInstallHint: () => <div data-testid="apple-install-hint" />,
}));

import { ConditionalShell } from "./conditional-shell";

afterEach(() => {
  vi.clearAllMocks();
});

describe("<ConditionalShell>", () => {
  describe("bare routes (/, /login, /onboarding, /terms, /privacy)", () => {
    it.each(["/", "/login", "/onboarding", "/onboarding/start", "/terms", "/privacy"])(
      "renders children directly without the navigation shell on %s",
      (pathname) => {
        mockUsePathname.mockReturnValue(pathname);
        render(
          <ConditionalShell user={null} isAdmin={false}>
            <div data-testid="page" />
          </ConditionalShell>,
        );

        expect(screen.getByTestId("page")).toBeInTheDocument();
        expect(screen.queryByTestId("app-shell")).toBeNull();
        expect(screen.queryByTestId("apple-install-hint")).toBeNull();
      },
    );

    it.each(["/", "/login", "/onboarding", "/onboarding/start"])(
      "keeps the shell hidden on %s even for an authenticated identity",
      (pathname) => {
        // Soft navigation can reach bare routes while the layout-computed identity is still authenticated.
        mockUsePathname.mockReturnValue(pathname);
        render(
          <ConditionalShell user={{ email: "a@b.c" }} isAdmin={true}>
            <div data-testid="page" />
          </ConditionalShell>,
        );

        expect(screen.queryByTestId("app-shell")).toBeNull();
      },
    );
  });

  describe("unknown routes (404) render bare", () => {
    it.each(["/this-route-does-not-exist", "/foobar", "/some/deep/unknown/path", "/cardgroupsX"])(
      "renders children directly without the navigation shell on %s",
      (pathname) => {
        mockUsePathname.mockReturnValue(pathname);
        render(
          <ConditionalShell user={{ email: "a@b.c" }} isAdmin={false}>
            <div data-testid="page" />
          </ConditionalShell>,
        );

        expect(screen.getByTestId("page")).toBeInTheDocument();
        expect(screen.queryByTestId("app-shell")).toBeNull();
        expect(screen.queryByTestId("apple-install-hint")).toBeNull();
      },
    );
  });

  describe("full-shell routes", () => {
    it.each([
      "/cardgroups",
      "/cardgroups/123",
      "/cards",
      "/cards/new",
      "/catalog",
      "/learn/123",
      "/profile",
      "/stats",
      "/admin/users",
    ])("mounts the navigation shell and install hint on %s", (pathname) => {
      mockUsePathname.mockReturnValue(pathname);
      render(
        <ConditionalShell user={{ email: "a@b.c" }} isAdmin={false}>
          <div data-testid="page" />
        </ConditionalShell>,
      );

      expect(screen.getByTestId("app-shell")).toBeInTheDocument();
      expect(screen.getByTestId("page")).toBeInTheDocument();
      expect(screen.getByTestId("toaster")).toBeInTheDocument();
      expect(screen.getByTestId("apple-install-hint")).toBeInTheDocument();
    });

    it("forwards user and isAdmin to AppShell", () => {
      mockUsePathname.mockReturnValue("/cardgroups");
      render(
        <ConditionalShell user={{ email: "admin@b.c" }} isAdmin={true}>
          <div />
        </ConditionalShell>,
      );

      const shell = screen.getByTestId("app-shell");
      expect(shell.getAttribute("data-email")).toBe("admin@b.c");
      expect(shell.getAttribute("data-is-admin")).toBe("true");
    });

    it("renders the anonymous shell when user is null", () => {
      mockUsePathname.mockReturnValue("/cardgroups");
      render(
        <ConditionalShell user={null} isAdmin={false}>
          <div />
        </ConditionalShell>,
      );

      const shell = screen.getByTestId("app-shell");
      expect(shell.getAttribute("data-email")).toBe("");
      expect(shell.getAttribute("data-is-admin")).toBe("false");
    });
  });

  describe("reacts to a client-side navigation (regression lock)", () => {
    it("drops the shell when navigating from a full route to a bare route", () => {
      mockUsePathname.mockReturnValue("/cardgroups");
      const { rerender } = render(
        <ConditionalShell user={{ email: "a@b.c" }} isAdmin={false}>
          <div data-testid="page" />
        </ConditionalShell>,
      );
      expect(screen.getByTestId("app-shell")).toBeInTheDocument();

      mockUsePathname.mockReturnValue("/login");
      rerender(
        <ConditionalShell user={{ email: "a@b.c" }} isAdmin={false}>
          <div data-testid="page" />
        </ConditionalShell>,
      );

      expect(screen.queryByTestId("app-shell")).toBeNull();
      expect(screen.getByTestId("page")).toBeInTheDocument();
    });

    it("mounts the shell when navigating from a bare route to a full route", () => {
      mockUsePathname.mockReturnValue("/login");
      const { rerender } = render(
        <ConditionalShell user={{ email: "a@b.c" }} isAdmin={false}>
          <div data-testid="page" />
        </ConditionalShell>,
      );
      expect(screen.queryByTestId("app-shell")).toBeNull();

      mockUsePathname.mockReturnValue("/cardgroups");
      rerender(
        <ConditionalShell user={{ email: "a@b.c" }} isAdmin={false}>
          <div data-testid="page" />
        </ConditionalShell>,
      );

      expect(screen.getByTestId("app-shell")).toBeInTheDocument();
    });
  });
});
