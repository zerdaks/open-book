import { expect, test } from "vitest";
import { places, type Place } from "./places";

test("lists the listed places, then landmarks the list lacks", () => {
  const jericho: Place = {
    name: "Jericho",
    kind: "town",
    coordinates: [31.87, 35.44],
  };
  const listed = [
    {
      name: "Haran",
      kind: "settlement",
      coordinates: [36.86, 39.03] as [number, number],
      href: "/places/haran-city/",
      certainty: "possible" as const,
      verseCount: 10,
    },
    {
      name: "Egypt",
      kind: "region",
      coordinates: [30.13, 31.31] as [number, number],
      href: "/places/egypt/",
    },
  ];

  expect(
    places(listed, [
      { name: "Egypt", kind: "region", coordinates: [30, 31] },
      jericho,
    ]),
  ).toEqual([
    {
      name: "Haran",
      kind: "town",
      coordinates: [36.86, 39.03],
      href: "/places/haran-city/",
      certainty: "possible",
      verseCount: 10,
    },
    {
      name: "Egypt",
      kind: "region",
      coordinates: [30.13, 31.31],
      href: "/places/egypt/",
    },
    jericho,
  ]);
});
