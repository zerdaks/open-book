// One border description of a region, as its page's front matter gives it: its
// places' latitudes and longitudes, in the order the text names them.
export interface Outline {
  label: string;
  style: number;
  coordinates: [number, number][];
}

// How an outline is drawn: its line's dashes and gaps, in line widths, its
// line's width in pixels, and how strongly it is filled. Every style is in the
// places' colour, so it reads in light and dark alike.
export interface LineStyle {
  dash: number[];
  width: number;
  fill: number;
}

// The line of each style, the first for style 1. Past the end, they repeat.
export const lineStyles: LineStyle[] = [
  { dash: [1, 0], width: 0.5, fill: 0.14 },
  { dash: [10, 6], width: 0.5, fill: 0.08 },
  { dash: [0.1, 4.5], width: 0.8, fill: 0.11 },
  { dash: [16, 6, 0.1, 6], width: 0.5, fill: 0.05 },
];

// Returns the line of a style, a whole number from 1.
export function lineStyle(style: number): LineStyle {
  const n = lineStyles.length;
  return lineStyles[(((style - 1) % n) + n) % n];
}

// The outlines as GeoJSON, the form the map draws.
export interface OutlineFeatures {
  type: "FeatureCollection";
  features: {
    type: "Feature";
    geometry: { type: "Polygon"; coordinates: [number, number][][] };
    properties: { label: string; style: number } & LineStyle;
  }[];
}

// Returns the outlines as closed shapes, in longitude and latitude as the map
// takes them, each with its style's line. The map fills them and draws their
// edges.
export function outlineFeatures(outlines: Outline[]): OutlineFeatures {
  return {
    type: "FeatureCollection",
    features: outlines.map(({ label, style, coordinates }) => {
      const points = coordinates.map(
        ([latitude, longitude]): [number, number] => [longitude, latitude],
      );
      return {
        type: "Feature" as const,
        geometry: {
          type: "Polygon" as const,
          coordinates: [[...points, points[0]]],
        },
        properties: { label, style, ...lineStyle(style) },
      };
    }),
  };
}

// Returns the south-west and north-east corners that hold every outline, in
// longitude and latitude, or nothing if there are none.
export function outlineBounds(
  outlines: Outline[],
): [[number, number], [number, number]] | undefined {
  const points = outlines.flatMap((outline) => outline.coordinates);
  if (points.length === 0) return undefined;
  const latitudes = points.map(([latitude]) => latitude);
  const longitudes = points.map(([, longitude]) => longitude);
  return [
    [Math.min(...longitudes), Math.min(...latitudes)],
    [Math.max(...longitudes), Math.max(...latitudes)],
  ];
}
