import { expect, test } from "vitest";
import {
  lineStyle,
  lineStyles,
  outlineBounds,
  outlineFeatures,
  type Outline,
} from "./outlines";

const genesis: Outline = {
  label: "Genesis 10:19",
  style: 1,
  coordinates: [
    [33.56, 35.37],
    [31.5, 34.46],
    [31.6, 35.5],
  ],
};

test("gives each style its line, and repeats the table past its end", () => {
  expect(lineStyle(1)).toEqual(lineStyles[0]);
  expect(lineStyle(2)).toEqual(lineStyles[1]);
  expect(lineStyle(lineStyles.length + 1)).toEqual(lineStyles[0]);
  expect(lineStyle(2 * lineStyles.length)).toEqual(
    lineStyles[lineStyles.length - 1],
  );
});

test("makes closed shapes in longitude and latitude, with their style's line", () => {
  const second = { ...genesis, label: "Numbers 34:2", style: 2 };

  expect(outlineFeatures([genesis, second]).features).toEqual([
    {
      type: "Feature",
      geometry: {
        type: "Polygon",
        coordinates: [
          [
            [35.37, 33.56],
            [34.46, 31.5],
            [35.5, 31.6],
            [35.37, 33.56],
          ],
        ],
      },
      properties: { label: "Genesis 10:19", style: 1, ...lineStyles[0] },
    },
    expect.objectContaining({
      properties: { label: "Numbers 34:2", style: 2, ...lineStyles[1] },
    }),
  ]);
});

test("bounds every outline's places, or nothing without outlines", () => {
  const north: Outline = { ...genesis, coordinates: [[34.1, 36.2]] };

  expect(outlineBounds([genesis, north])).toEqual([
    [34.46, 31.5],
    [36.2, 34.1],
  ]);
  expect(outlineBounds([])).toBeUndefined();
});
