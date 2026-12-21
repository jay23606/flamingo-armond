import { unstable_doesMiddlewareMatch } from "next/experimental/testing/server";
import { describe, expect, it } from "vitest";
import { config } from "./middleware";

// Middleware cookie refreshes would race with handler writes on the same response.
describe("middleware matcher", () => {
  it.each([
    "/auth/callback",
    "/auth/verify-session",
    "/auth/verify-session?reason=x",
    "/api/graphql",
  ])("does not run for %s", (path) => {
    expect(unstable_doesMiddlewareMatch({ config, url: path })).toBe(false);
  });

  it.each(["/", "/login", "/login?reason=session_invalid", "/cardgroups"])(
    "runs for %s",
    (path) => {
      expect(unstable_doesMiddlewareMatch({ config, url: path })).toBe(true);
    },
  );
});
