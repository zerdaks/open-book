import { expect, test } from "vitest";
import { typesLine } from "./place";

test("starts each type with a capital letter", () => {
  expect(typesLine(["region", "settlement"])).toBe("Region · Settlement");
});
