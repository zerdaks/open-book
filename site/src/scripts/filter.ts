// Filters a list of entries by name as the reader types, keeping the larger
// events of a matching part and hiding headings left with no row.
import { filter, type Row } from "../lib/filter";

const form = document.querySelector<HTMLFormElement>("form.filter");
const list = document.querySelector<HTMLElement>("article.list");
const none = document.querySelector<HTMLElement>(".filter-none");
const input = form?.querySelector("input");

// The row's own name: its link's text, leaving out its parts.
const nameOf = (item: HTMLLIElement) =>
  item.querySelector(":scope > a")?.textContent ?? item.textContent ?? "";

// The heading a top-level list comes under: the last one before it.
function headingOf(top: Element, headings: Element[]): number | undefined {
  for (
    let at = top.previousElementSibling;
    at;
    at = at.previousElementSibling
  ) {
    const index = headings.indexOf(at);
    if (index >= 0) return index;
  }
  return undefined;
}

if (form && list && input && list.querySelector("li")) {
  form.hidden = false;
  form.addEventListener("submit", (event) => event.preventDefault());

  input.addEventListener("input", () => {
    // Read the list again each time, leaving out the order not in view.
    const inView = (element: Element) => !element.closest("[data-off]");
    const items = [...list.querySelectorAll("li")].filter(inView);
    const headings = [...list.querySelectorAll(":scope > h2")].filter(inView);
    const rows: Row[] = items.map((item) => {
      const larger = item.parentElement?.closest("li");
      const top = item.closest("article.list > ul");
      return {
        name: nameOf(item),
        otherNames: item.dataset.otherNames?.split("|"),
        parent: larger ? items.indexOf(larger) : undefined,
        section: top ? headingOf(top, headings) : undefined,
      };
    });

    const shown = filter(rows, headings.length, input.value);
    items.forEach((item, i) => (item.hidden = !shown.rows[i]));
    headings.forEach((heading, i) => {
      (heading as HTMLElement).hidden = !shown.sections[i];
    });
    if (none) none.hidden = shown.rows.some(Boolean);
  });
}
