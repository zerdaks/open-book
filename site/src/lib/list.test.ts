import { expect, test } from "vitest";
import { chronologyLine } from "./list";

test("starts with a capital letter", () => {
  expect(chronologyLine("traditional")).toBe("Traditional chronology");
});
