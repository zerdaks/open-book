// A place on the maps, at its latitude and longitude. A region or a body of
// water is shown as a name alone, since one point can't mark it.
export interface Place {
  name: string;
  kind: "town" | "region" | "water";
  coordinates: [number, number];
  // The address of its page, if it has one.
  href?: string;
}

// The front matter of a place's page, as far as the maps need it.
export interface PlacePage {
  title: string;
  coordinates?: [number, number];
  // What OpenBible.info calls it, such as "settlement" or "region".
  kind?: string;
}

// Returns the places to show on the maps: those with a page, by its address,
// then the landmarks that don't have one yet.
export function places(
  pages: Record<string, PlacePage>,
  landmarks: Place[],
): Place[] {
  const own = Object.entries(pages).flatMap(([href, page]): Place[] => {
    if (!page.coordinates) return [];
    return [
      {
        // A map has no need of what tells two names apart, as in "Haran (city)".
        name: page.title.replace(/ \(.*\)$/, ""),
        kind: page.kind === "region" ? "region" : "town",
        coordinates: page.coordinates,
        href,
      },
    ];
  });
  const names = new Set(own.map((place) => place.name));

  return [...own, ...landmarks.filter((place) => !names.has(place.name))];
}
