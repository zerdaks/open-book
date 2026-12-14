// Gives each verse its ID, such as "v12", so that a link to a verse lands on
// it. Plain Markdown, which the pages are written in, has no way to do so.
import { verseId } from "../lib/verse";

for (const number of document.querySelectorAll(
  ".chapter > p > strong:first-child",
)) {
  const id = verseId(number.textContent);
  if (id && number.parentElement) number.parentElement.id = id;
}

// The browser may have looked for the verse before it had its ID, so ask again.
// On a reload or a return to the page, it restores the reader's place instead.
const [visit] = performance.getEntriesByType("navigation");
if (
  location.hash &&
  (visit as PerformanceNavigationTiming | undefined)?.type === "navigate"
) {
  location.replace(location.hash);
}
