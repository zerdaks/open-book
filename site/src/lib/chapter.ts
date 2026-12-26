// What a chapter's page shows, from internal/pages/chapter.go.
export interface Chapter {
  name: string;
  description: string;
  previous?: ChapterLink;
  next?: ChapterLink;
  verses: { number: string; text: VersePart[] }[];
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
