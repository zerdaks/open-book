// One border description of a region, as places.json gives it: its
// places' latitudes and longitudes, in the order the text names them.
export interface Outline {
  label: string;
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

// The line of each outline, by its position in the list. Past the end, they repeat.
export const lineStyles: LineStyle[] = [
  { dash: [1, 0], width: 0.5, fill: 0.14 },
  { dash: [10, 6], width: 0.5, fill: 0.08 },
  { dash: [0.1, 4.5], width: 0.8, fill: 0.11 },
  { dash: [16, 6, 0.1, 6], width: 0.5, fill: 0.05 },
];

// Returns the line of the outline at a position in the list, from 0.
export function lineStyle(position: number): LineStyle {
  return lineStyles[position % lineStyles.length];
}

// The outlines as GeoJSON, the form the map draws.
export interface OutlineFeatures {
  type: "FeatureCollection";
  features: {
    type: "Feature";
    geometry: { type: "Polygon"; coordinates: [number, number][][] };
    properties: { label: string; position: number } & LineStyle;
  }[];
}

// Returns the outlines as closed shapes, in longitude and latitude as the map
// takes them, each with its position's line. The map fills them and draws their
// edges.
export function outlineFeatures(outlines: Outline[]): OutlineFeatures {
  return {
    type: "FeatureCollection",
    features: outlines.map(({ label, coordinates }, position) => {
      const points = coordinates.map(
        ([latitude, longitude]): [number, number] => [longitude, latitude],
      );
      return {
        type: "Feature" as const,
        geometry: {
          type: "Polygon" as const,
          coordinates: [[...points, points[0]]],
        },
        properties: { label, position, ...lineStyle(position) },
      };
    }),
  };
}
