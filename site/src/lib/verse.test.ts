import { describe, expect, it } from "vitest";
import { parseVerseBlockId } from "./verse";

describe("parseVerseBlockId", () => {
  it("reads the verse number", () => {
    expect(parseVerseBlockId("^v1")).toBe(1);
    expect(parseVerseBlockId("^v176")).toBe(176);
  });

  it("rejects anything that is not a verse block ID", () => {
    for (const id of ["v1", "^v", "^v0", "^v01", "^va", "^v1 ", "^x1"]) {
      expect(parseVerseBlockId(id)).toBeNull();
    }
  });
});
