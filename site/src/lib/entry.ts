// What the pages of people, places, groups, events, periods and claims
// share, from
// internal/pages/link.go and mention.go.

// It has no address if it has no note yet.
export interface Link {
  name: string;
  href?: string;
  // Only on a person's page, for a link that may be wrong.
  uncertain?: boolean;
}

// A row of facts, left out if it has no text, links or tags.
export interface Fact {
  label: string;
  text?: string;
  // Another site's page, which the text links to
  href?: string;
  // Small, after the text, such as "traditional chronology"
  note?: string;
  links?: Link[];
  // Shown as written, such as "tradition/christian"
  tags?: string[];
}

// A verse that names the page's person, place or group.
export interface Mention {
  verse: Link;
  text: { text: string; named?: boolean }[];
}

// Returns the links as a row of facts, labelled "Sibling" for one and "Siblings"
// for several.
export function countedFact(one: string, many: string, links: Link[]): Fact {
  return { label: links.length === 1 ? one : many, links };
}
