// One border description of a region, as its page's front matter gives it: its
// places' latitudes and longitudes, in the order the text names them.
export interface Outline {
  label: string;
  style: number;
  coordinates: [number, number][];
}

// How an outline's line is drawn: its dashes and gaps, in line widths, and its
// width in pixels. Every style is in the places' colour, so it reads in light
// and dark alike.
export interface LineStyle {
  dash: number[];
  width: number;
}

// The line of each style, the first for style 1. Past the end, they repeat.
export const lineStyles: LineStyle[] = [
  { dash: [1, 0], width: 2 },
  { dash: [4, 2], width: 2 },
  { dash: [0.5, 1.5], width: 2.5 },
  { dash: [6, 2, 1, 2], width: 1.5 },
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
    geometry: { type: "LineString"; coordinates: [number, number][] };
    properties: { label: string; style: number } & LineStyle;
  }[];
}

// Returns the outlines as closed lines, in longitude and latitude as the map
// takes them, each with its style's line.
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
          type: "LineString" as const,
          coordinates: [...points, points[0]],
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
