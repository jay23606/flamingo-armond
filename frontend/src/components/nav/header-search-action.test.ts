import { describe, expect, it } from "vitest";
import { shouldShowHeaderSearch } from "./header-search-action";

describe("shouldShowHeaderSearch", () => {
  it("returns true on filterable list routes", () => {
    expect(shouldShowHeaderSearch("/cardgroups")).toBe(true);
    expect(shouldShowHeaderSearch("/catalog")).toBe(true);
    expect(shouldShowHeaderSearch("/admin/masters")).toBe(true);
    expect(shouldShowHeaderSearch("/admin/users")).toBe(true);
  });

  it("returns true on the nested card-list edit routes", () => {
    expect(shouldShowHeaderSearch("/cardgroups/abc/edit")).toBe(true);
    expect(shouldShowHeaderSearch("/cardgroups/abc/edit/")).toBe(true);
    expect(shouldShowHeaderSearch("/admin/masters/abc/edit")).toBe(true);
    expect(shouldShowHeaderSearch("/admin/masters/abc/edit/")).toBe(true);
  });

  it("returns true on the catalog deck-detail route", () => {
    expect(shouldShowHeaderSearch("/catalog/abc")).toBe(true);
    expect(shouldShowHeaderSearch("/catalog/abc/")).toBe(true);
  });

  it("returns false on non-filterable routes", () => {
    expect(shouldShowHeaderSearch("/")).toBe(false);
    expect(shouldShowHeaderSearch("/learn/123")).toBe(false);
  });

  it("returns false on the detail (non-edit) routes", () => {
    expect(shouldShowHeaderSearch("/cardgroups/abc")).toBe(false);
    expect(shouldShowHeaderSearch("/admin/masters/abc")).toBe(false);
  });
});
