import { describe, expect, it } from "vitest";
import { byLetter } from "./sort";

describe("byLetter", () => {
  it("sorts by name and divides by first letter", () => {
    expect(byLetter(["Terah", "Abraham", "Arphaxad", "Shem"])).toEqual([
      { letter: "A", rows: [1, 2] },
      { letter: "S", rows: [3] },
      { letter: "T", rows: [0] },
    ]);
  });

  it("ignores case and accents", () => {
    expect(byLetter(["élie", "Eber", "adam"])).toEqual([
      { letter: "A", rows: [2] },
      { letter: "E", rows: [1, 0] },
    ]);
  });

  it("keeps equal names in their order", () => {
    expect(byLetter(["Nahor", "Nahor"])).toEqual([
      { letter: "N", rows: [0, 1] },
    ]);
  });

  it("puts a name that starts with no letter first, under #", () => {
    expect(byLetter(["Zion", "1 Esdras"])).toEqual([
      { letter: "#", rows: [1] },
      { letter: "Z", rows: [0] },
    ]);
  });

  it("returns nothing for no rows", () => {
    expect(byLetter([])).toEqual([]);
  });
});
