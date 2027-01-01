import type { Link } from "./entry";
import type { DatedEntry } from "./list";

// What an event's page shows, from internal/pages/event.go.
export interface Event {
  name: string;
  other_names: string[];
  // Such as "1921 BC"
  when?: string;
  chronology?: string;
  participants: Link[];
  locations: Link[];
  period?: Link;
  part_of?: Link;
  parts: Link[];
  follows?: Link;
  followed_by: Link[];
  verses: Link[];
  before: DatedEntry[];
  after: DatedEntry[];
  // The timeline's chronology, such as "traditional"
  dated_by?: string;
  wikidata?: string;
  sources: string[];
}
