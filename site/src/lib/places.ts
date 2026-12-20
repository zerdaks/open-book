import type { Outline } from "./outlines";

// What a map draws a place as, from internal/site/kinds.yaml. A region or water
// is shown as a name alone, since one point can't mark it; any other kind has a
// dot.
export type Kind =
  "settlement" | "region" | "water" | "landform" | "structure" | "other";

// A place on the maps, at its latitude and longitude.
export interface Place {
  name: string;
  kind: Kind;
  coordinates: [number, number];
  // The address of its page, if it has one.
  href?: string;
  // How sure OpenBible.info is of its location, if not known.
  certainty?: "probable" | "possible";
  // How many verses of the Bible name it, which ranks its name among others.
  verseCount?: number;
  // A region's borders as the text describes them.
  outlines?: Outline[];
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

// A landmark, a place typed by hand until it is imported.
export type Landmark = Omit<Place, "kind"> & {
  kind: "town" | "region" | "water";
};

// Returns the places to show on the maps: those the build lists, then the
// landmarks it doesn't list yet, a town among them as a settlement.
export function places(listed: Place[], landmarks: Landmark[]): Place[] {
  const names = new Set(listed.map((place) => place.name));

  return [
    ...listed,
    ...landmarks
      .filter((place) => !names.has(place.name))
      .map((place): Place => ({
        ...place,
        kind: place.kind === "town" ? "settlement" : place.kind,
      })),
  ];
}
