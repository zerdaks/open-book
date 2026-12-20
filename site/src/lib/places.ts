import type { Outline } from "./outlines";

// A place on the maps, at its latitude and longitude. A region or a body of
// water is shown as a name alone, since one point can't mark it.
export interface Place {
  name: string;
  kind: "town" | "region" | "water";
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

// A place as the build lists it in places.json, its kind as OpenBible.info
// calls it, such as "settlement".
export type ListedPlace = Omit<Place, "kind"> & { kind?: string };

// Returns the places to show on the maps: those the build lists, then the
// landmarks it doesn't list yet.
export function places(listed: ListedPlace[], landmarks: Place[]): Place[] {
  const own = listed.map((place): Place => ({
    ...place,
    kind: place.kind === "region" ? "region" : "town",
  }));
  const names = new Set(own.map((place) => place.name));

  return [...own, ...landmarks.filter((place) => !names.has(place.name))];
}
