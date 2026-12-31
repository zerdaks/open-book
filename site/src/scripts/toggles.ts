// Switches each annotation type's marking on and off. A hidden type is a
// "hide-<type>" class on the root element, which the stylesheet acts on, and
// the choice is remembered across pages. One button switches every type at once.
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

const toggles = document.querySelector<HTMLElement>(".toggles");
const hidden: readonly string[] = parseHidden(localStorage.getItem(storageKey));
apply(hidden);

if (toggles) {
  const inputs = [...toggles.querySelectorAll<HTMLInputElement>("input")];
  const button = toggles.querySelector("button");

  // The button names what it will do: hide all only when every type shows.
  const allShown = () => inputs.every((input) => input.checked);
  const label = () => {
    if (button) button.textContent = allShown() ? "Hide all" : "Show all";
  };

  const update = () => {
    const now = inputs
      .filter((input) => !input.checked)
      .map((input) => input.name);
    localStorage.setItem(storageKey, JSON.stringify(now));
    apply(now);
    label();
  };

  for (const input of inputs) input.checked = !hidden.includes(input.name);
  label();

  toggles.addEventListener("change", update);
  button?.addEventListener("click", () => {
    const show = !allShown();
    for (const input of inputs) input.checked = show;
    update();
  });
}
