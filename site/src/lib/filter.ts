import { curly } from "./curly";

// A row of a list of entries: its name, its other names, if any, the row it is
// part of, if any, and the heading it comes under, if any.
export interface Row {
  name: string;
  otherNames?: string[];
  parent?: number;
  section?: number;
}

// What a filter leaves in view: for each row, and for each heading, whether it
// shows.
export interface Shown {
  rows: boolean[];
  sections: boolean[];
}

// Returns text in lower case, without accents and with curly apostrophes, so that
// "Noe" finds "Noé".
export function fold(text: string): string {
  return curly(text).normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
}

// Returns what shows when a list of rows under a number of headings is
// filtered by what the reader typed: the rows with a name that contains it,
// and the rows they are part of, so that a part keeps its place; and the
// headings with a row left. Nothing typed shows everything.
export function filter(rows: Row[], sections: number, typed: string): Shown {
  const query = fold(typed.trim());
  const shown = rows.map(({ name, otherNames = [] }) =>
    [name, ...otherNames].some((each) => fold(each).includes(query)),
  );

  rows.forEach((row, i) => {
    if (!shown[i]) return;
    const seen = new Set([i]);
    for (
      let at = row.parent;
      at !== undefined && !seen.has(at);
      at = rows[at].parent
    ) {
      seen.add(at);
      shown[at] = true;
    }
  });

  const kept = Array.from({ length: sections }, () => false);
  rows.forEach((row, i) => {
    if (shown[i] && row.section !== undefined) kept[row.section] = true;
  });

  return { rows: shown, sections: kept };
}
