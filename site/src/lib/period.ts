import type { Link } from "./entry";
import type { DatedEntry } from "./list";

// What a period's page shows, from internal/pages/period.go.
export interface Period {
  name: string;
  other_names: string[];
  // Such as "2126 BC to 1921 BC"
  when?: string;
  chronology?: string;
  participants: Link[];
  follows?: Link;
  followed_by: Link[];
  events: Link[];
  before: DatedEntry[];
  after: DatedEntry[];
  // The timeline's chronology, such as "traditional"
  dated_by?: string;
  wikidata?: string;
  sources: string[];
}
