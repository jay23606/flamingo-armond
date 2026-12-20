import { afterEach, describe, expect, it, vi } from "vitest";
import enMessages from "../../messages/en.json";
import jaMessages from "../../messages/ja.json";
import type { Locale } from "./config";
import { loadMessages } from "./load-messages";

describe("loadMessages", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("loads the requested locale catalog", async () => {
    // language-policy.md restricts translated UI copy to the catalogs.
    expect(await loadMessages("ja")).toEqual(jaMessages);
  });

  it("falls back to the default catalog and logs when the requested catalog is missing", async () => {
    const errorSpy = vi.spyOn(console, "error").mockImplementation(() => {});

    const messages = await loadMessages("xx" as Locale);

    expect(messages).toEqual(enMessages);
    expect(errorSpy).toHaveBeenCalled();
  });
});
