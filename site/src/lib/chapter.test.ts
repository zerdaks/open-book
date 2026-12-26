import { describe, expect, it } from "vitest";
import { byHighlight } from "./chapter";

describe("byHighlight", () => {
  it("keeps a highlight with a link inside it together", () => {
    const after = { text: "After this " };
    const abram = {
      text: "Abram",
      href: "/people/abraham/",
      highlighted: true,
    };
    const went = { text: " went", highlighted: true };
    const on = { text: " on to " };
    const canaan = { text: "Canaan", href: "/places/canaan-land/" };

    expect(byHighlight([after, abram, went, on, canaan])).toEqual([
      [after],
      [abram, went],
      [on, canaan],
    ]);
  });

  it("returns nothing for a verse with no text", () => {
    expect(byHighlight([])).toEqual([]);
  });
});
