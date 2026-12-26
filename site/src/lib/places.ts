import type { Outline } from "./outlines";

// What a map draws a place as, from internal/mapdata/kinds.go. A region or water
// is shown as a name alone, since one point can't mark it; any other kind has a
// dot.
export type Kind =
  "settlement" | "region" | "water" | "landform" | "structure" | "other";

// A place on the maps, at its latitude and longitude.
export interface Place {
  name: string;
  kind: Kind;
  coordinate_location: [number, number];
  // The address of its page, if it has one.
  href?: string;
  // How sure the decisions are of its identification, if not certain.
  certainty?: "probable" | "possible";
  // How many verses of the Bible name it, which ranks its name among others.
  verse_count?: number;
  // A region's borders as the text describes them.
  outlines?: Outline[];
  // How its own map opens, which the build gives every place it lists.
  view?: View;
}

// How a place's map opens, centred on it: fitted to bounds, the south-west and
// north-east corners as latitude and longitude, when it has them, else at zoom.
export interface View {
  zoom?: number;
  bounds?: [[number, number], [number, number]];
}

// The front matter of a place's page, as far as its map needs it: whether it
// has one, and the words of the map's bar.
export interface PlacePage {
  title: string;
  map?: boolean;
  // What OpenBible.info calls it, such as "settlement" or "region".
  kind?: string;
  certainty?: "probable" | "possible";
}
