import { describe, expect, it } from "vitest";
import { verseId } from "./verse";

describe("verseId", () => {
  it("names a verse by its number", () => {
    expect(verseId("1")).toBe("v1");
    expect(verseId("176")).toBe("v176");
  });

  it("rejects anything that is not a verse number", () => {
    for (const text of ["", "0", "01", "v1", "1 ", "1–5", "Haran"]) {
      expect(verseId(text)).toBeNull();
    }
  });
});
