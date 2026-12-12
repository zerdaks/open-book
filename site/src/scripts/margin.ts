// Makes the last item of a margin note, such as "+12", a button that opens the
// full list of the verse's cross-references, which the item holds. Esc, or a
// click anywhere else, closes it.
let opened: HTMLButtonElement | undefined;

function close() {
  opened?.setAttribute("aria-expanded", "false");
  opened = undefined;
}

for (const list of document.querySelectorAll(".chapter > ul ul")) {
  const count = list.previousSibling;
  if (!count) continue;

  const button = document.createElement("button");
  button.type = "button";
  button.textContent = count.textContent?.trim() ?? "";
  button.title = "All cross-references";
  button.setAttribute("aria-expanded", "false");
  button.addEventListener("click", () => {
    const wasOpen = opened === button;
    close();
    if (wasOpen) return;
    button.setAttribute("aria-expanded", "true");
    opened = button;
  });
  count.replaceWith(button);
}

addEventListener("keydown", (event) => {
  if (event.key !== "Escape" || !opened) return;
  // Keep the keyboard's place if it was inside the list.
  if (opened.parentElement?.contains(document.activeElement)) opened.focus();
  close();
});

addEventListener("click", (event) => {
  if (!opened?.parentElement?.contains(event.target as Node)) close();
});
