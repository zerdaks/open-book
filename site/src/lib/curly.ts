// Returns text with curly apostrophes, as the Bible text has.
export function curly(text: string): string {
  return text.replaceAll("'", "’");
}
