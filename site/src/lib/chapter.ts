// What a chapter's page shows, from internal/pages/chapter.go and margin.go.
export interface Chapter {
  name: string;
  description: string;
  previous?: ChapterLink;
  next?: ChapterLink;
  verses: { number: string; text: VersePart[]; margin?: Margin }[];
}

// It has no address if the chapter is not in the vault.
export interface ChapterLink {
  name: string;
  href?: string;
}

export interface VersePart {
  text: string;
  href?: string;
  highlighted?: boolean;
}

// What stands beside a verse.
export interface Margin {
  periods?: { name: string; href: string }[];
  events?: { name: string; href: string }[];
  claims?: { name: string; href: string }[];
  // A verse has no address if its chapter is not in the vault.
  related?: { name: string; href?: string; score?: number }[];
}

// Returns a verse's parts, with neighbours that are highlighted alike together,
// so that a highlight with a link inside it is drawn as one.
export function byHighlight(parts: VersePart[]): VersePart[][] {
  const runs: VersePart[][] = [];
  for (const part of parts) {
    const last = runs.at(-1);
    if (last && !last[0].highlighted === !part.highlighted) last.push(part);
    else runs.push([part]);
  }
  return runs;
}

// Returns a verse's text with "…" for "...", as in Genesis 3:22.
export function verseText(text: string): string {
  return text.replaceAll("...", "…");
}
