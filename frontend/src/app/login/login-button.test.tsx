// @vitest-environment happy-dom
import { screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { renderWithIntl } from "@/test/render-with-intl";
import { LoginButton } from "./login-button";

// Importing the component must never reach the real Supabase client.
vi.mock("@/lib/supabase/client", () => ({
  createSupabaseBrowserClient: vi.fn(),
}));

describe("<LoginButton>", () => {
  it("renders the localized Google sign-in label", () => {
    renderWithIntl(<LoginButton />);

    expect(screen.getByRole("button", { name: /continue with google/i })).toBeInTheDocument();
  });
});
