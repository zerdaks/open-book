import { expect, it } from "vitest";
import { curly } from "./curly";

it("curls every apostrophe", () => {
  expect(curly("Joseph's brothers at Diviners' Oak")).toBe(
    "Joseph’s brothers at Diviners’ Oak",
  );
});
