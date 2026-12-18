// Switches a list between its own order, by count or by date, and by name. By
// name, each entry is a row of its own under a heading for its first letter,
// and the parts of events leave their larger events. Built once, the order not
// in view is kept in the page, marked data-off.
import { byLetter } from "../lib/sort";

const list = document.querySelector<HTMLElement>("article.list");
const button = document.querySelector<HTMLButtonElement>("form.filter .sort");
const input = document.querySelector<HTMLInputElement>("form.filter input");

// What the list's own order is called, by its type.
const ownOrder: Record<string, string> = {
  people: "Sort by count",
  places: "Sort by count",
  events: "Sort by date",
  periods: "Sort by date",
};

// A copy of a row without its parts.
function rowOf(item: HTMLLIElement): HTMLLIElement {
  const row = item.cloneNode(false) as HTMLLIElement;
  for (const child of item.childNodes) {
    if (!(child instanceof HTMLUListElement)) row.append(child.cloneNode(true));
  }
  row.hidden = false;
  return row;
}

// Builds the list by name: a heading and a list for each first letter.
function byName(items: HTMLLIElement[]): HTMLElement[] {
  const names = items.map(
    (item) => item.querySelector(":scope > a")?.textContent ?? "",
  );
  return byLetter(names).flatMap(({ letter, rows }) => {
    const heading = document.createElement("h2");
    heading.textContent = letter;
    const ul = document.createElement("ul");
    ul.append(...rows.map((i) => rowOf(items[i])));
    return [heading, ul];
  });
}

const label = list ? ownOrder[list.dataset.type ?? ""] : undefined;

if (list && button && label && list.querySelector("li")) {
  // The list's own headings and lists, after its opening line.
  const own = [...list.children].filter(
    (child) => child.tagName === "H2" || child.tagName === "UL",
  );
  let named: HTMLElement[] = [];
  let sorted = false;

  button.textContent = "Sort A–Z";
  button.hidden = false;

  button.addEventListener("click", () => {
    if (named.length === 0) {
      named = byName([...list.querySelectorAll("li")]);
      named.forEach((element) => element.setAttribute("data-off", ""));
      list.append(...named);
    }

    sorted = !sorted;
    for (const element of own) element.toggleAttribute("data-off", sorted);
    for (const element of named) element.toggleAttribute("data-off", !sorted);
    button.textContent = sorted ? label : "Sort A–Z";
    button.setAttribute("aria-pressed", String(sorted));

    // Filter the order now in view as the other was.
    input?.dispatchEvent(new Event("input"));
  });
}
