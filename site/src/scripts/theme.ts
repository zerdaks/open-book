// Switches the colour scheme between light and dark. The system's scheme is
// the default. A choice that differs from it is a data-theme attribute on the
// root element, which the stylesheet acts on, and is remembered across pages.
// Base.astro applies it before the page is drawn.
const storageKey = "open-book:theme";
const root = document.documentElement;
const systemDark = matchMedia("(prefers-color-scheme: dark)");

const button = document.querySelector<HTMLButtonElement>("button.theme");

if (button) {
  const system = () => (systemDark.matches ? "dark" : "light");

  // The scheme the button switches to, which is also what it is named after.
  const other = () =>
    (root.dataset.theme ?? system()) === "dark" ? "light" : "dark";
  const label = () => {
    button.textContent = other() === "dark" ? "Dark mode" : "Light mode";
  };

  label();
  button.hidden = false;
  systemDark.addEventListener("change", label);

  button.addEventListener("click", () => {
    const chosen = other();
    if (chosen === system()) {
      // Back to the system's scheme, so follow it again.
      localStorage.removeItem(storageKey);
      delete root.dataset.theme;
    } else {
      localStorage.setItem(storageKey, chosen);
      root.dataset.theme = chosen;
    }
    label();
  });
}
