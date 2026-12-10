// Returns the verse number in a block ID such as "^v12", or null if the
// text is not a verse block ID.
export function parseVerseBlockId(id: string): number | null {
  const match = /^\^v([1-9]\d*)$/.exec(id);
  return match ? Number(match[1]) : null;
}
