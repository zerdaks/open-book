// Folds a person's family tree, which the page holds in full under its "Family
// tree" heading: a numbered list of ancestors ending with the person, then a
// nested list of descendants. Each fold is a button with a count, such as "+4".

function countButton(count: number, title: string): HTMLButtonElement {
  const button = document.createElement("button");
  button.type = "button";
  button.textContent = `+${count}`;
  button.title = title;
  return button;
}

// A long line of ancestors shows the earliest, the nearest two and the person.
const line = [
  ...document.querySelectorAll<HTMLLIElement>("#family-tree + ol > li"),
];
if (line.length > 5) {
  const folded = line.slice(1, -3);
  const button = countButton(folded.length, "Show them all");
  const item = document.createElement("li");
  item.append(button);
  for (const ancestor of folded) ancestor.hidden = true;
  folded[0].before(item);

  button.addEventListener("click", () => {
    for (const ancestor of folded) ancestor.hidden = false;
    item.remove();
    // Keep the keyboard's place, which was on the button.
    folded[0].querySelector("a")?.focus();
  });
}

// Children and grandchildren show; each grandchild's descendants are folded.
for (const list of document.querySelectorAll<HTMLUListElement>(
  "#family-tree + ol + ul ul ul",
)) {
  const count = list.querySelectorAll("li").length;
  const button = countButton(count, "Later generations");

  const show = (shown: boolean) => {
    list.hidden = !shown;
    button.setAttribute("aria-expanded", String(shown));
  };
  show(false);
  button.addEventListener("click", () => show(list.hidden !== false));
  list.before(button);
}
