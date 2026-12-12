// Switches the colour scheme between the system's, light and dark. A choice of
// light or dark is a data-theme attribute on the root element, which the
// stylesheet acts on, and is remembered across pages. Base.astro applies it
// before the page is drawn.
const storageKey = "open-book:theme";
const root = document.documentElement;

const form = document.querySelector<HTMLFormElement>("form.theme");

if (form) {
  const inputs = [...form.querySelectorAll<HTMLInputElement>("input")];
  const current = root.dataset.theme ?? "auto";
  for (const input of inputs) input.checked = input.value === current;

  form.addEventListener("change", () => {
    const chosen = inputs.find((input) => input.checked)?.value ?? "auto";
    if (chosen === "auto") {
      localStorage.removeItem(storageKey);
      delete root.dataset.theme;
    } else {
      localStorage.setItem(storageKey, chosen);
      root.dataset.theme = chosen;
    }
  });
}
