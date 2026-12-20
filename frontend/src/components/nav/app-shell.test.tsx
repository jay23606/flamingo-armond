// @vitest-environment happy-dom
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithIntl } from "@/test/render-with-intl";
import enMessages from "../../../messages/en.json";
import jaMessages from "../../../messages/ja.json";

vi.mock("next/link", () => ({
  default: ({
    children,
    ...rest
  }: React.AnchorHTMLAttributes<HTMLAnchorElement> & { children?: React.ReactNode }) => (
    <a {...rest}>{children}</a>
  ),
}));

const mockUsePathname = vi.fn();
vi.mock("next/navigation", () => ({
  useRouter: vi.fn(() => ({ replace: vi.fn(), refresh: vi.fn(), push: vi.fn() })),
  usePathname: () => mockUsePathname(),
  useSearchParams: () => new URLSearchParams(),
}));

vi.mock("./logout-button", () => ({
  LogoutButton: () => (
    <button type="button" data-testid="logout-button">
      Sign out
    </button>
  ),
}));

vi.mock("@/components/pwa/offline-banner", () => ({
  OfflineBanner: () => <div data-testid="offline-banner" />,
}));

import { AppShell } from "./app-shell";

const SIGNED_IN_USER = { email: "shell-user@example.com" };

beforeEach(() => {
  Object.defineProperty(window, "matchMedia", {
    writable: true,
    configurable: true,
    value: vi.fn().mockImplementation((query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })),
  });
  mockUsePathname.mockReturnValue("/");
});

afterEach(() => {
  vi.restoreAllMocks();
});

describe("<AppShell>", () => {
  describe("S1 — responsive containers are both present in the DOM", () => {
    it("rail container has the hidden-on-mobile class and mobile header has the hidden-on-desktop class", () => {
      renderWithIntl(
        <AppShell user={SIGNED_IN_USER} isAdmin={false}>
          <div />
        </AppShell>,
      );

      const railContainer = screen.getByTestId("rail-container");
      expect(railContainer).toBeInTheDocument();
      expect(railContainer.className).toContain("hidden");
      expect(railContainer.className).toContain("md:flex");

      const mobileHeader = screen.getByTestId("mobile-header");
      expect(mobileHeader).toBeInTheDocument();
      expect(mobileHeader.className).toContain("md:hidden");
    });

    it("labels the desktop rail from the Nav catalog namespace", () => {
      renderWithIntl(
        <AppShell user={SIGNED_IN_USER} isAdmin={false}>
          <div />
        </AppShell>,
      );

      expect(screen.getByTestId("rail-container")).toHaveAttribute(
        "aria-label",
        enMessages.Nav.primaryNavigation,
      );
    });

    it("mounts the offline banner in the content column", () => {
      renderWithIntl(
        <AppShell user={SIGNED_IN_USER} isAdmin={false}>
          <div />
        </AppShell>,
      );

      expect(screen.getByTestId("offline-banner")).toBeInTheDocument();
    });

    it("localizes the rail aria-label so assistive tech matches the page locale", () => {
      renderWithIntl(
        <AppShell user={SIGNED_IN_USER} isAdmin={false}>
          <div />
        </AppShell>,
        { locale: "ja", messages: jaMessages },
      );

      expect(screen.getByTestId("rail-container")).toHaveAttribute(
        "aria-label",
        jaMessages.Nav.primaryNavigation,
      );
    });
  });

  describe("S2 — mobile menu trigger is present with the Settings icon", () => {
    it("contains a button with aria-label 'Open menu' (the Settings icon trigger)", () => {
      renderWithIntl(
        <AppShell user={SIGNED_IN_USER} isAdmin={false}>
          <div />
        </AppShell>,
      );

      expect(screen.getByRole("button", { name: /^open menu$/i })).toBeInTheDocument();
    });
  });

  describe("S3 — does not render the email in the mobile header", () => {
    it("does not render the signed-in user's email inside the mobile header", () => {
      renderWithIntl(
        <AppShell user={SIGNED_IN_USER} isAdmin={false}>
          <div />
        </AppShell>,
      );

      const mobileHeader = screen.getByTestId("mobile-header");
      expect(within(mobileHeader).queryByText(/@/)).toBeNull();
    });
  });

  describe("S4 — anonymous user", () => {
    it("renders no email in the mobile header, no rail nav items, and a Sign in link when user is null", () => {
      mockUsePathname.mockReturnValue("/cardgroups");
      renderWithIntl(
        <AppShell user={null} isAdmin={false}>
          <div />
        </AppShell>,
      );

      const mobileHeader = screen.getByTestId("mobile-header");
      expect(mobileHeader).not.toHaveTextContent("@");

      expect(screen.queryByRole("link", { name: /cardgroups/i })).toBeNull();
      expect(screen.queryByRole("link", { name: /profile/i })).toBeNull();
      expect(screen.queryByRole("link", { name: /admin/i })).toBeNull();
      expect(screen.queryByRole("link", { name: /settings/i })).toBeNull();

      expect(screen.getByRole("link", { name: /sign in/i })).toBeInTheDocument();
    });
  });

  describe("S4b — anonymous on /login: no Sign in links", () => {
    it("anonymous on /login: zero Sign in links across both surfaces", () => {
      mockUsePathname.mockReturnValue("/login");
      renderWithIntl(
        <AppShell user={null} isAdmin={false}>
          <div />
        </AppShell>,
      );

      expect(screen.queryAllByRole("link", { name: /sign in/i })).toHaveLength(0);
    });
  });

  describe("S5 — children render inside main content area", () => {
    it("a sentinel child passed via the children prop is present in the document", () => {
      renderWithIntl(
        <AppShell user={SIGNED_IN_USER} isAdmin={false}>
          <div data-testid="content">hello</div>
        </AppShell>,
      );

      expect(screen.getByTestId("content")).toBeInTheDocument();
      expect(screen.getByTestId("content")).toHaveTextContent("hello");
    });
  });

  describe("S7 — content column carries min-w-0 to prevent horizontal overflow", () => {
    it("the column wrapping the mobile header + main content has the min-w-0 class", () => {
      renderWithIntl(
        <AppShell user={SIGNED_IN_USER} isAdmin={false}>
          <div />
        </AppShell>,
      );

      // The test environment has no layout engine, so assert the class instead of measured width.
      const contentColumn = screen.getByTestId("mobile-header").parentElement;
      expect(contentColumn).not.toBeNull();
      expect(contentColumn?.className).toContain("min-w-0");
    });
  });

  describe("S6 — isAdmin=true: Admin sub-links appear in both rail and drawer", () => {
    it("the rail body contains the admin sub-links (Users, Roles) when isAdmin=true", () => {
      mockUsePathname.mockReturnValue("/");
      renderWithIntl(
        <AppShell user={SIGNED_IN_USER} isAdmin={true}>
          <div />
        </AppShell>,
      );

      const railContainer = screen.getByTestId("rail-container");
      expect(railContainer.querySelector("a[href='/admin/users']")).not.toBeNull();
      expect(railContainer.querySelector("a[href='/admin/roles']")).not.toBeNull();
    });

    it("the drawer body contains the admin sub-links (Users, Roles) when isAdmin=true", async () => {
      const user = userEvent.setup();
      mockUsePathname.mockReturnValue("/");
      renderWithIntl(
        <AppShell user={SIGNED_IN_USER} isAdmin={true}>
          <div />
        </AppShell>,
      );

      const drawerTrigger = screen.getByRole("button", { name: /^open menu$/i });
      await user.click(drawerTrigger);

      expect(screen.getByRole("link", { name: /users/i })).toHaveAttribute("href", "/admin/users");
      expect(screen.getByRole("link", { name: /roles/i })).toHaveAttribute("href", "/admin/roles");
    });
  });
});
