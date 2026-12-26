import type { Link, Mention } from "./entry";

// What a person's page shows, from internal/pages/person.go.
export interface Person {
  name: string;
  other_names: string[];
  born?: string;
  died?: string;
  chronology?: string;
  father?: Link;
  mother?: Link;
  spouses: Link[];
  siblings: Link[];
  children: Link[];
  place_of_birth?: Link;
  place_of_death?: Link;
  member_of: Link[];
  certainty?: string;
  family_tree: { ancestors: Link[]; descendants: Descendant[] };
  events: Link[];
  periods: Link[];
  mentions: Mention[];
  sources: string[];
}

export interface Descendant extends Link {
  children: Descendant[];
}
