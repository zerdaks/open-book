// What the pages that list every entry of a type show, from
// internal/pages/list.go and dated_list.go.

// People, places or groups.
export interface List {
  entries: {
    name: string;
    other_names?: string[];
    href: string;
    verses?: number;
  }[];
}

// Events or periods.
export interface DatedList {
  centuries: { name: string; entries: DatedEntry[] }[];
}

export interface DatedEntry {
  name: string;
  href: string;
  when?: string;
  // The events inside this one.
  parts?: DatedEntry[];
}
