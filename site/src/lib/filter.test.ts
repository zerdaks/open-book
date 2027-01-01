import { describe, expect, it } from "vitest";
import { filter, fold, type Row } from "./filter";

const people: Row[] = [
  { name: "Abraham" },
  { name: "Nahor (son of Terah)" },
  { name: "Terah" },
  { name: "Nahor (son of Serug)" },
];

describe("fold", () => {
  it("drops case and accents", () => {
    expect(fold("Noé ÉLIE")).toBe("noe elie");
  });
});

describe("filter", () => {
  it("shows every row when nothing is typed", () => {
    expect(filter(people, 0, "  ").rows).toEqual([true, true, true, true]);
  });

  it("shows the rows whose name contains the text, in any case", () => {
    expect(filter(people, 0, "NAH").rows).toEqual([false, true, false, true]);
  });

  it("shows the rows with another name that contains the text", () => {
    const rows: Row[] = [
      { name: "Abraham", otherNames: ["Abram"] },
      { name: "Sarah", otherNames: ["Sarai", "Sara"] },
    ];

    expect(filter(rows, 0, "abram").rows).toEqual([true, false]);
  });

  it("ignores accents on either side", () => {
    expect(filter([{ name: "Noé" }, { name: "Noah" }], 0, "noe").rows).toEqual([
      true,
      false,
    ]);
    expect(filter([{ name: "Noe" }], 0, "Noé").rows).toEqual([true]);
  });

  it("ignores the kind of apostrophe on either side", () => {
    expect(filter([{ name: "Diviners’ Oak" }], 0, "s' oak").rows).toEqual([
      true,
    ]);
    expect(filter([{ name: "Diviners' Oak" }], 0, "s’ oak").rows).toEqual([
      true,
    ]);
  });

  it("keeps the larger events of a matching part, but not its siblings", () => {
    const events: Row[] = [
      { name: "Holy Week", section: 0 },
      { name: "Triumphal Entry", parent: 0, section: 0 },
      { name: "Last Supper", parent: 0, section: 0 },
      { name: "Foot washing", parent: 2, section: 0 },
      { name: "Pentecost", section: 1 },
    ];

    expect(filter(events, 2, "foot")).toEqual({
      rows: [true, false, true, true, false],
      sections: [true, false],
    });
  });

  it("hides every heading when nothing matches", () => {
    const rows: Row[] = [
      { name: "Birth of Eber", section: 0 },
      { name: "Death of Eber", section: 1 },
    ];

    expect(filter(rows, 2, "abraham")).toEqual({
      rows: [false, false],
      sections: [false, false],
    });
  });

  it("stops at rows that are part of each other", () => {
    const rows: Row[] = [
      { name: "A", parent: 1 },
      { name: "B", parent: 0 },
    ];

    expect(filter(rows, 0, "a").rows).toEqual([true, true]);
  });
});
