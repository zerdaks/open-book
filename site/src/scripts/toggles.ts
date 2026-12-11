// Switches each annotation type's marking on and off. A hidden type is a
// "hide-<type>" class on the root element, which the stylesheet acts on, and
// the choice is remembered across pages.
import { annotationTypes, parseHidden } from "../lib/toggles";

const storageKey = "open-book:hidden";

function apply(hidden: readonly string[]): void {
  for (const { key } of annotationTypes) {
    document.documentElement.classList.toggle(
      `hide-${key}`,
      hidden.includes(key),
    );
  }
}

const form = document.querySelector<HTMLFormElement>("form.toggles");
const hidden: readonly string[] = parseHidden(localStorage.getItem(storageKey));
apply(hidden);

if (form) {
  const inputs = [...form.querySelectorAll<HTMLInputElement>("input")];
  for (const input of inputs) input.checked = !hidden.includes(input.name);

  form.addEventListener("change", () => {
    const now = inputs
      .filter((input) => !input.checked)
      .map((input) => input.name);
    localStorage.setItem(storageKey, JSON.stringify(now));
    apply(now);
  });
}
