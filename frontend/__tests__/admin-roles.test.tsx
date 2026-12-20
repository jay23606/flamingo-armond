// @vitest-environment happy-dom

const REDIRECT_PREFIX = "REDIRECT:";

vi.mock("@/lib/apollo/server", () => ({
  gqlFetch: vi.fn(),
}));

vi.mock("@apollo/client/react", () => ({
  useLazyQuery: vi.fn(() => [vi.fn(), { data: null, error: null, loading: false }]),
  useMutation: vi.fn(() => [vi.fn(), { error: null, loading: false, reset: vi.fn() }]),
}));

vi.mock("@/lib/undo-delete", () => ({
  useUndoDelete: vi.fn(() => ({ scheduleDelete: vi.fn() })),
  UndoDeleteProvider: ({ children }: { children: React.ReactNode }) => children,
}));

// Next.js redirects abort rendering by throwing.
vi.mock("next/navigation", () => ({
  redirect: vi.fn((path: string) => {
    throw new Error(`${REDIRECT_PREFIX}${path}`);
  }),
  usePathname: () => "/admin/roles",
  useRouter: () => ({ push: vi.fn(), refresh: vi.fn(), replace: vi.fn() }),
  useSearchParams: () => new URLSearchParams(""),
}));

import { screen } from "@testing-library/react";
import { redirect } from "next/navigation";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import AdminRolesPage from "@/app/admin/roles/page";
import { gqlFetch } from "@/lib/apollo/server";
import { renderWithIntl } from "@/test/render-with-intl";

type RoleStub = { __typename: "Role"; id: string; name: string };

function makeRole(id: string, name: string): RoleStub {
  return { __typename: "Role", id, name };
}

function mockRoles(roles: RoleStub[]): void {
  vi.mocked(gqlFetch).mockResolvedValue({ roles } as never);
}

function mockGqlFetchError(err: Error): void {
  vi.mocked(gqlFetch).mockRejectedValue(err);
}

const ADMIN_ROLE = makeRole("role-admin", "admin");
const GENERAL_ROLE = makeRole("role-general", "general");
const EDITOR_ROLE = makeRole("role-editor", "editor");

let consoleErrorSpy: ReturnType<typeof vi.spyOn>;

beforeEach(() => {
  vi.clearAllMocks();
  consoleErrorSpy = vi.spyOn(console, "error").mockImplementation(() => {});
});

afterEach(() => {
  consoleErrorSpy.mockRestore();
  vi.restoreAllMocks();
});

describe("AdminRolesPage (page-level SSR seed)", () => {
  it("renders all three role names seeded via gqlFetch", async () => {
    mockRoles([ADMIN_ROLE, GENERAL_ROLE, EDITOR_ROLE]);

    const tree = await AdminRolesPage();
    renderWithIntl(tree as React.ReactElement);

    const roleNames = screen.getAllByTestId("admin-role-name");
    const textContent = roleNames.map((el) => el.textContent);

    expect(textContent).toContain("admin");
    expect(textContent).toContain("general");
    expect(textContent).toContain("editor");

    expect(screen.getByTestId("admin-role-row-role-admin")).toBeInTheDocument();
    expect(screen.getByTestId("admin-role-row-role-general")).toBeInTheDocument();
    expect(screen.getByTestId("admin-role-row-role-editor")).toBeInTheDocument();
  });

  it("renders no role rows when gqlFetch returns an empty list", async () => {
    mockRoles([]);

    const tree = await AdminRolesPage();
    renderWithIntl(tree as React.ReactElement);

    expect(screen.queryAllByTestId("admin-role-name")).toHaveLength(0);

    expect(screen.getByTestId("admin-roles-empty")).toBeInTheDocument();
    expect(screen.queryByTestId("admin-roles-list")).toBeNull();

    expect(screen.getByTestId("admin-roles-new-btn")).toBeInTheDocument();
  });

  it("propagates a non-auth gqlFetch error and logs a redacted, scoped error", async () => {
    const networkErr = new Error("network failure");
    mockGqlFetchError(networkErr);

    await expect(AdminRolesPage()).rejects.toBe(networkErr);

    expect(redirect).not.toHaveBeenCalled();
    // Error messages and objects may contain PII.
    expect(consoleErrorSpy).toHaveBeenCalledWith(expect.stringContaining("[admin/roles]"), {
      name: "Error",
    });
  });

  it("redirects to / on UNAUTHENTICATED without logging (admin pages → /, not /login)", async () => {
    mockGqlFetchError(
      new Error(`GraphQL errors: ${JSON.stringify([{ extensions: { code: "UNAUTHENTICATED" } }])}`),
    );

    await expect(AdminRolesPage()).rejects.toThrow(`${REDIRECT_PREFIX}/`);

    expect(redirect).toHaveBeenCalledWith("/");
    expect(consoleErrorSpy).not.toHaveBeenCalled();
  });

  it("redirects to / on FORBIDDEN without logging", async () => {
    mockGqlFetchError(
      new Error(`GraphQL errors: ${JSON.stringify([{ extensions: { code: "FORBIDDEN" } }])}`),
    );

    await expect(AdminRolesPage()).rejects.toThrow(`${REDIRECT_PREFIX}/`);

    expect(redirect).toHaveBeenCalledWith("/");
    expect(consoleErrorSpy).not.toHaveBeenCalled();
  });
});
