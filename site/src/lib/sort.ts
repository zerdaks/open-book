import { fold } from "./filter";

// One letter's share of a list sorted by name: the letter, and the indexes of
// its rows in order.
export interface Letter {
  letter: string;
  rows: number[];
}

// Returns rows' names sorted by name, ignoring case and accents, and divided by
// first letter. A name that starts with no letter goes under "#", first.
export function byLetter(names: string[]): Letter[] {
  const order = names
    .map((name, index) => ({ key: fold(name.trim()), index }))
    .sort((x, y) => x.key.localeCompare(y.key, "en") || x.index - y.index);

  const letters: Letter[] = [];
  for (const { key, index } of order) {
    const first = key.charAt(0);
    const letter = /\p{L}/u.test(first) ? first.toUpperCase() : "#";
    const last = letters.at(-1);
    if (last?.letter === letter) last.rows.push(index);
    else letters.push({ letter, rows: [index] });
  }

  const other = letters.findIndex(({ letter }) => letter === "#");
  if (other > 0) letters.unshift(...letters.splice(other, 1));
  return letters;
}
