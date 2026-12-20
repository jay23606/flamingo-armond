import { describe, expect, it } from "vitest";
import { hasCards } from "./types";

describe("hasCards", () => {
  it("returns false for an empty list", () => {
    expect(hasCards([])).toBe(false);
  });

  it("returns true for a list with one or more cards", () => {
    expect(hasCards([{ id: "c-1" }])).toBe(true);
    expect(hasCards([{ id: "c-1" }, { id: "c-2" }])).toBe(true);
  });
});
