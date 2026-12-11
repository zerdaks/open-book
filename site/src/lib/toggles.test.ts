import { describe, expect, it } from "vitest";
import { parseHidden } from "./toggles";

describe("parseHidden", () => {
  it("hides nothing when nothing is stored", () => {
    expect(parseHidden(null)).toEqual([]);
  });

  it("keeps known types in their order", () => {
    expect(parseHidden('["events", "places"]')).toEqual(["places", "events"]);
  });

  it("drops unknown types", () => {
    expect(parseHidden('["places", "maps"]')).toEqual(["places"]);
  });

  it("hides nothing when the value is not a list", () => {
    expect(parseHidden('"places"')).toEqual([]);
    expect(parseHidden("not json")).toEqual([]);
  });
});
