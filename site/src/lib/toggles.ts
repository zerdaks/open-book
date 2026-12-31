// The annotation types a reader can switch on and off. Each key is the first
// folder of its links' addresses, except cross-references, which link to
// chapters under /bible/, and highlights, which are not links.
export const annotationTypes = [
  { key: "people", label: "People" },
  { key: "places", label: "Places" },
  { key: "groups", label: "Groups" },
  { key: "events", label: "Events" },
  { key: "periods", label: "Periods" },
  { key: "cross-references", label: "Cross-refs" },
  { key: "highlights", label: "Highlights" },
  { key: "claims", label: "Claims" },
] as const;

export type AnnotationType = (typeof annotationTypes)[number]["key"];

// Reads the hidden types as stored, keeping only known types. Anything else,
// such as nothing stored or a value from an older version, hides nothing.
export function parseHidden(stored: string | null): AnnotationType[] {
  if (stored === null) return [];
  let value: unknown;
  try {
    value = JSON.parse(stored);
  } catch {
    return [];
  }
  if (!Array.isArray(value)) return [];
  return annotationTypes
    .map(({ key }) => key)
    .filter((key) => value.includes(key));
}
