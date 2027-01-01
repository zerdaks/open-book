import { expect, test } from "vitest";
import { countedFact } from "./entry";

const lot = { name: "Lot" };
const iscah = { name: "Iscah" };

test("labels one link in the singular", () => {
  expect(countedFact("Sibling", "Siblings", [lot])).toEqual({
    label: "Sibling",
    links: [lot],
  });
});

test("labels several links in the plural", () => {
  expect(countedFact("Sibling", "Siblings", [lot, iscah])).toEqual({
    label: "Siblings",
    links: [lot, iscah],
  });
});
