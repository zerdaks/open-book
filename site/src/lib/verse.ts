// Returns the ID of the verse with a number such as "12", which is what links
// to a verse end with, or null if the text is not a verse number.
export function verseId(number: string): string | null {
  return /^[1-9]\d*$/.test(number) ? `v${number}` : null;
}
