// @vitest-environment happy-dom
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import GlobalError from "./global-error";

describe("<GlobalError>", () => {
  // React warns when the test renders <html> inside the existing document body.
  const domNestingPattern =
    /Warning: validateDOMNesting|Warning:.*<html>|Warning:.*<body>|Cannot update a component|An update to.*inside a test/;

  let consoleErrorSpy: ReturnType<typeof vi.spyOn>;

  beforeEach(() => {
    consoleErrorSpy = vi.spyOn(console, "error").mockImplementation((...args) => {
      const msg = typeof args[0] === "string" ? args[0] : "";
      if (domNestingPattern.test(msg)) return;
    });
  });

  afterEach(() => {
    consoleErrorSpy.mockRestore();
  });

  it("renders the fallback heading and message", () => {
    render(
      <GlobalError
        error={Object.assign(new Error("Render error"), { digest: undefined })}
        reset={vi.fn()}
      />,
    );

    expect(screen.getByRole("heading", { name: /something went wrong/i })).toBeInTheDocument();
    expect(screen.getByText(/unexpected error occurred/i)).toBeInTheDocument();
  });

  it("renders a Try again button and a Go to home link", () => {
    render(
      <GlobalError
        error={Object.assign(new Error("Render error"), { digest: undefined })}
        reset={vi.fn()}
      />,
    );

    expect(screen.getByRole("button", { name: /try again/i })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /go to home/i })).toHaveAttribute("href", "/");
  });

  it("calls reset() when Try again is clicked", async () => {
    const user = userEvent.setup();
    const reset = vi.fn();

    render(
      <GlobalError
        error={Object.assign(new Error("Render error"), { digest: undefined })}
        reset={reset}
      />,
    );

    await user.click(screen.getByRole("button", { name: /try again/i }));

    expect(reset).toHaveBeenCalledOnce();
  });

  it("logs error to console.error with [global-error] scope prefix", () => {
    consoleErrorSpy.mockRestore();
    const logSpy = vi.spyOn(console, "error").mockImplementation((...args) => {
      const msg = typeof args[0] === "string" ? args[0] : "";
      if (domNestingPattern.test(msg)) return;
    });

    render(
      <GlobalError
        error={Object.assign(new Error("Something broke"), { digest: "abc123" })}
        reset={vi.fn()}
      />,
    );

    expect(logSpy).toHaveBeenCalledWith(
      "[global-error]",
      expect.objectContaining({
        message: "Something broke",
        digest: "abc123",
      }),
    );

    logSpy.mockRestore();
    // Keep afterEach's mockRestore harmless.
    consoleErrorSpy = vi.spyOn(console, "error").mockImplementation(() => {});
  });
});
