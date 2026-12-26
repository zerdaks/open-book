import type { Link, Mention } from "./entry";

// What a group's page shows, from internal/pages/group.go.
export interface Group {
  name: string;
  other_names: string[];
  members: Link[];
  part_of?: Link;
  subgroups: Link[];
  certainty?: string;
  events: Link[];
  periods: Link[];
  mentions: Mention[];
  sources: string[];
}
