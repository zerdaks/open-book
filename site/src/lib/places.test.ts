import { expect, test } from "vitest";
import { places, type Place } from "./places";

test("lists places with coordinates, then landmarks without a page", () => {
  const jericho: Place = {
    name: "Jericho",
    kind: "town",
    coordinates: [31.87, 35.44],
  };
  const pages = {
    "/places/haran-city/": {
      title: "Haran (city)",
      coordinates: [36.86, 39.03] as [number, number],
      kind: "settlement",
    },
    "/places/egypt/": {
      title: "Egypt",
      coordinates: [30.13, 31.31] as [number, number],
      kind: "region",
    },
    "/places/judah/": { title: "Judah" },
  };

  expect(
    places(pages, [
      { name: "Egypt", kind: "region", coordinates: [30, 31] },
      jericho,
    ]),
  ).toEqual([
    {
      name: "Haran",
      kind: "town",
      coordinates: [36.86, 39.03],
      href: "/places/haran-city/",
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
