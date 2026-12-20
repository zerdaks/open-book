// Opens a place's map over its page, from the page's link to OpenStreetMap,
// which still works without this script. The map shows land, water and places
// in the Bible, with a scale; today's borders, countries and large cities show
// only when the reader asks. Nothing is loaded until the reader opens it.
import type {
  ExpressionSpecification,
  FilterSpecification,
  Map,
  StyleSpecification,
} from "maplibre-gl";
import {
  lineStyle,
  outlineBounds,
  outlineFeatures,
  type Outline,
} from "../lib/outlines";
import {
  places as withLandmarks,
  type Kind,
  type Landmark,
  type Place,
} from "../lib/places";

const tiles = "https://tiles.openfreemap.org";

const dialog = document.querySelector<HTMLDialogElement>("dialog.map");
const link = document.querySelector<HTMLAnchorElement>(
  '.entry a[href^="https://www.openstreetmap.org/"]',
);
if (dialog && link) addMap(dialog, link);

function addMap(dialog: HTMLDialogElement, link: HTMLAnchorElement) {
  const view = dialog.querySelector<HTMLElement>(".view");
  const modern = dialog.querySelector<HTMLButtonElement>(".modern");
  const legend = dialog.querySelector<HTMLElement>(".legend");
  if (!view) return;
  // The buttons that show or hide each of the place's outlines, made when the
  // map opens.
  let outlineButtons: HTMLButtonElement[] = [];
  let map: Map | undefined;
  // Where the map opened, for the button that returns to it.
  let start: { center: [number, number]; zoom: number } | undefined;

  // Shows or hides today's borders, countries and cities.
  function showModern(shown: boolean) {
    modern?.setAttribute("aria-pressed", String(shown));
    for (const layer of modernLayers) {
      if (map?.getLayer(layer))
        map.setLayoutProperty(layer, "visibility", shown ? "visible" : "none");
    }
  }

  // Draws only the outlines whose buttons are pressed.
  function shownOutlines(): FilterSpecification {
    const styles = outlineButtons
      .filter((button) => button.getAttribute("aria-pressed") === "true")
      .map((button) => Number(button.dataset.style));
    return ["in", ["get", "style"], ["literal", styles]];
  }

  async function draw(view: HTMLElement) {
    view.textContent = "Loading the map…";
    try {
      const [
        library,
        { default: worker },
        { default: css },
        { default: landmarks },
        response,
      ] = await Promise.all([
        import("maplibre-gl"),
        import("maplibre-gl/dist/maplibre-gl-worker.mjs?url"),
        import("maplibre-gl/dist/maplibre-gl.css?url"),
        import("../data/landmarks.json"),
        fetch(`${import.meta.env.BASE_URL}places.json`),
      ]);
      const listed: Place[] = await response.json();
      const places = withLandmarks(listed, landmarks as Landmark[]);
      await addStylesheet(css);
      const here = places.find((place) => place.href === location.pathname);
      if (!here) throw new Error("this place is not on the map");
      // The reader may have closed the map meanwhile.
      if (!dialog.open || map) return;

      view.textContent = "";
      library.setWorkerUrl(worker);
      const outlines = here.outlines ?? [];
      outlineButtons = outlines.map(outlineButton);
      if (outlineButtons.length > 0) view.after(outlineList(outlineButtons));
      const [latitude, longitude] = here.coordinates;
      start = { center: [longitude, latitude], zoom: zoom(places, here) };
      // A region with outlines opens with all of them in view.
      const bounds = outlineBounds(outlines);
      map = new library.Map({
        container: view,
        style: style(places, here, outlines, shownOutlines()),
        ...start,
        ...(bounds && { bounds, fitBoundsOptions: { padding: 48 } }),
        maxZoom: 13,
        dragRotate: false,
        pitchWithRotate: false,
        touchPitch: false,
        attributionControl: { compact: false },
      });
      if (bounds) {
        const { lng, lat } = map.getCenter();
        start = { center: [lng, lat], zoom: map.getZoom() };
      }
      map.touchZoomRotate.disableRotation();
      map.keyboard.disableRotation();
      map.addControl(
        new library.ScaleControl({ maxWidth: 120, unit: "metric" }),
        "bottom-left",
      );
      showModern(modern?.getAttribute("aria-pressed") === "true");
      map.once("styledata", () => {
        for (const [kind, name] of Object.entries(dotColours)) {
          const size = kind === "other" ? 3.5 : 5;
          for (const shape of ["dot", "ring"] as const) {
            map?.addImage(`${shape}-${kind}`, mark(colour(name), shape, size), {
              pixelRatio: 2,
            });
          }
        }
      });
      // The legend explains the ring while one is in view.
      map.on("idle", () => {
        if (legend) legend.hidden = !map || !ringInView(map);
      });
    } catch {
      view.textContent = "The map could not be loaded.";
    }
  }

  link.addEventListener("click", (event) => {
    // Leave "open in a new tab" to the browser.
    if (event.metaKey || event.ctrlKey || event.shiftKey) return;
    event.preventDefault();
    dialog.showModal();
    draw(view);
  });

  const on = (button: string, action: () => void) =>
    dialog.querySelector(button)?.addEventListener("click", action);
  on(".modern", () =>
    showModern(modern?.getAttribute("aria-pressed") !== "true"),
  );
  on(".centre", () => start && map?.flyTo(start));
  dialog.addEventListener("click", (event) => {
    const button = (event.target as Element).closest(".outlines button");
    if (!button) return;
    const shown = button.getAttribute("aria-pressed") !== "true";
    button.setAttribute("aria-pressed", String(shown));
    for (const layer of ["outline-fills", "outlines"]) {
      if (map?.getLayer(layer)) map.setFilter(layer, shownOutlines());
    }
  });
  on(".in", () => map?.zoomIn());
  on(".out", () => map?.zoomOut());
  on(".close", () => dialog.close());
  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) dialog.close();
  });
  dialog.addEventListener("close", () => {
    if (legend) legend.hidden = true;
    dialog.querySelector(".outlines")?.remove();
    outlineButtons = [];
    map?.remove();
    map = undefined;
  });
}

// Returns the list that shows or hides each outline.
function outlineList(buttons: HTMLButtonElement[]): HTMLUListElement {
  const list = document.createElement("ul");
  list.className = "outlines";
  list.setAttribute("aria-label", "Borders as the text describes them");
  for (const button of buttons) {
    const item = document.createElement("li");
    item.append(button);
    list.append(item);
  }
  return list;
}

// Returns the button that shows or hides an outline, beside a sample of its
// line.
function outlineButton({ label, style }: Outline): HTMLButtonElement {
  const { dash, width } = lineStyle(style);
  const button = document.createElement("button");
  button.type = "button";
  button.setAttribute("aria-pressed", "true");
  button.dataset.style = String(style);
  button.title = `Show or hide the border of ${label}`;
  const svg = "http://www.w3.org/2000/svg";
  const sample = document.createElementNS(svg, "svg");
  sample.setAttribute("viewBox", "0 0 24 6");
  sample.setAttribute("aria-hidden", "true");
  const line = document.createElementNS(svg, "line");
  for (const [name, value] of Object.entries({
    x1: "3",
    y1: "3",
    x2: "21",
    y2: "3",
    "stroke-width": String(width),
    "stroke-dasharray": dash.map((d) => d * width).join(" "),
  })) {
    line.setAttribute(name, value);
  }
  sample.append(line);
  button.append(sample, label);
  return button;
}

// Adds the library's stylesheet, ahead of the site's own so that the site's
// rules win. Imported the usual way, it would load with every entry page.
async function addStylesheet(href: string) {
  if (document.querySelector(`link[href="${href}"]`)) return;
  const sheet = document.createElement("link");
  sheet.rel = "stylesheet";
  sheet.href = href;
  await new Promise((resolve, reject) => {
    sheet.addEventListener("load", resolve);
    sheet.addEventListener("error", reject);
    document.head.prepend(sheet);
  });
}

// Returns a closer view of a town with others near it, and a wider one of a
// region or a remote town.
function zoom(places: Place[], here: Place): number {
  const near = places.filter(
    ({ coordinates: [latitude, longitude] }) =>
      Math.abs(latitude - here.coordinates[0]) < 1 &&
      Math.abs(longitude - here.coordinates[1]) < 1.5,
  );
  return here.kind !== "region" && near.length > 4 ? 7.3 : 5;
}

// Returns one of the stylesheet's colours, as the chosen scheme has it now.
function colour(name: string): string {
  const probe = document.createElement("i");
  probe.style.color = `var(${name})`;
  dialog?.append(probe);
  const value = getComputedStyle(probe).color;
  probe.remove();
  return value;
}

// The kinds shown as a name alone, since one point can't mark them.
const unmarked: Kind[] = ["region", "water"];
const isUnmarked: ExpressionSpecification = [
  "in",
  ["get", "kind"],
  ["literal", unmarked],
];

// The colour of each other kind's dot.
const dotColours: Record<Exclude<Kind, "region" | "water">, string> = {
  settlement: "--muted",
  landform: "--landform",
  structure: "--structure",
  other: "--other-place",
};

// Draws the mark beside a name: a dot of the given radius, or a ring for a
// place whose location is only possible. It is an image so that the two are
// hidden together where names would overlap.
function mark(
  colour: string,
  shape: "dot" | "ring",
  radius: number,
): ImageData {
  const pen = new OffscreenCanvas(12, 12).getContext("2d");
  if (!pen) return new ImageData(12, 12);
  if (shape === "dot") {
    pen.fillStyle = colour;
    pen.arc(6, 6, radius, 0, 2 * Math.PI);
    pen.fill();
  } else {
    pen.strokeStyle = colour;
    pen.lineWidth = 2;
    pen.arc(6, 6, radius - 1, 0, 2 * Math.PI);
    pen.stroke();
  }
  return pen.getImageData(0, 0, 12, 12);
}

// Returns whether a place whose location is only possible is drawn in view.
function ringInView(map: Map): boolean {
  return map
    .queryRenderedFeatures({ layers: ["this-place", "names"] })
    .some(
      ({ properties }) =>
        properties.certainty === "possible" &&
        !unmarked.includes(properties.kind),
    );
}

// How many verses name a landmark, which has no count until it is imported.
const landmarkVerses = 50;

// The count above which a place's name is larger.
const muchNamed = 100;

// The number of verses that name a place, for ranking its name.
const verses: ExpressionSpecification = [
  "coalesce",
  ["get", "verseCount"],
  landmarkVerses,
];

// The layers of today's world, hidden until the reader asks for them.
const modernLayers = ["borders", "countries", "cities"];

// The name of a feature of the map service, in English where it has one.
const englishName: ExpressionSpecification = [
  "coalesce",
  ["get", "name:en"],
  ["get", "name_en"],
  ["get", "name"],
];

function style(
  places: Place[],
  here: Place,
  outlines: Outline[],
  shown: FilterSpecification,
): StyleSpecification {
  const paper = colour("--paper");
  const hidden = { visibility: "none" } as const;
  return {
    version: 8,
    glyphs: `${tiles}/fonts/{fontstack}/{range}.pbf`,
    sources: {
      tiles: { type: "vector", url: `${tiles}/planet` },
      places: {
        type: "geojson",
        data: {
          type: "FeatureCollection",
          features: places.map((place) => ({
            type: "Feature",
            geometry: {
              type: "Point",
              coordinates: [place.coordinates[1], place.coordinates[0]],
            },
            properties: {
              name: place.name,
              kind: place.kind,
              here: place === here,
              certainty: place.certainty,
              verseCount: place.verseCount,
            },
          })),
        },
      },
      outlines: { type: "geojson", data: outlineFeatures(outlines) },
    },
    layers: [
      {
        id: "land",
        type: "background",
        paint: { "background-color": paper },
      },
      {
        id: "water",
        type: "fill",
        source: "tiles",
        "source-layer": "water",
        paint: { "fill-color": colour("--water") },
      },
      {
        id: "rivers",
        type: "line",
        source: "tiles",
        "source-layer": "waterway",
        filter: ["==", ["get", "class"], "river"],
        paint: { "line-color": colour("--river"), "line-width": 1.2 },
      },
      {
        id: "borders",
        type: "line",
        source: "tiles",
        "source-layer": "boundary",
        filter: [
          "all",
          ["==", ["get", "admin_level"], 2],
          ["!=", ["get", "maritime"], 1],
        ],
        layout: hidden,
        paint: {
          "line-color": colour("--modern"),
          "line-width": 1,
          "line-dasharray": [3, 2],
        },
      },
      {
        id: "countries",
        type: "symbol",
        source: "tiles",
        "source-layer": "place",
        filter: ["==", ["get", "class"], "country"],
        layout: {
          ...hidden,
          "text-field": englishName,
          "text-font": ["Noto Sans Regular"],
          "text-size": 11,
          "text-transform": "uppercase",
          "text-letter-spacing": 0.2,
        },
        paint: {
          "text-color": colour("--modern"),
          "text-halo-color": paper,
          "text-halo-width": 1.5,
        },
      },
      {
        id: "cities",
        type: "symbol",
        source: "tiles",
        "source-layer": "place",
        filter: [
          "all",
          ["==", ["get", "class"], "city"],
          ["<=", ["get", "rank"], 5],
        ],
        layout: {
          ...hidden,
          "text-field": englishName,
          "text-font": ["Noto Sans Italic"],
          "text-size": 10.5,
        },
        paint: {
          "text-color": colour("--modern"),
          "text-halo-color": paper,
          "text-halo-width": 1.5,
        },
      },
      {
        // The land within a region's borders as the text describes them, a
        // light wash under their edges.
        id: "outline-fills",
        type: "fill",
        source: "outlines",
        filter: shown,
        paint: {
          "fill-color": colour("--places"),
          "fill-opacity": ["get", "fill"],
        },
      },
      {
        // A region's borders as the text describes them, below the names.
        id: "outlines",
        type: "line",
        source: "outlines",
        filter: shown,
        layout: { "line-join": "round", "line-cap": "round" },
        paint: {
          "line-color": colour("--places"),
          "line-width": ["get", "width"],
          "line-dasharray": ["array", "number", ["get", "dash"]],
        },
      },
      {
        id: "this-place",
        type: "circle",
        source: "places",
        filter: ["all", ["get", "here"], ["!", isUnmarked]],
        paint: {
          // A ring, if its location is only possible.
          "circle-color": [
            "case",
            ["==", ["get", "certainty"], "possible"],
            paper,
            colour("--places"),
          ],
          "circle-radius": 3.5,
          "circle-stroke-color": [
            "case",
            ["==", ["get", "certainty"], "possible"],
            colour("--places"),
            paper,
          ],
          "circle-stroke-width": [
            "case",
            ["==", ["get", "certainty"], "possible"],
            1.5,
            1,
          ],
        },
      },
      {
        id: "names",
        type: "symbol",
        source: "places",
        layout: {
          // Where names would overlap, this place shows, then the place named
          // in the most verses.
          "symbol-sort-key": ["case", ["get", "here"], -1e6, ["-", verses]],
          // This place's mark is the circle below; a region has none.
          "icon-image": [
            "case",
            ["any", ["get", "here"], isUnmarked],
            "",
            [
              "concat",
              [
                "case",
                ["==", ["get", "certainty"], "possible"],
                "ring-",
                "dot-",
              ],
              ["get", "kind"],
            ],
          ],
          "text-field": ["get", "name"],
          "text-font": [
            "match",
            ["get", "kind"],
            "water",
            ["literal", ["Noto Sans Italic"]],
            ["literal", ["Noto Sans Regular"]],
          ],
          "text-size": [
            "case",
            ["get", "here"],
            13.5,
            ["case", [">=", verses, muchNamed], 13, 11.5],
          ],
          "text-letter-spacing": ["match", ["get", "kind"], "region", 0.15, 0],
          "text-variable-anchor-offset": [
            "match",
            ["get", "kind"],
            ["region", "water"],
            ["literal", ["center", [0, 0]]],
            [
              "literal",
              ["left", [0.8, 0], "right", [-0.8, 0], "top", [0, 0.7]],
            ],
          ],
        },
        paint: {
          "text-color": [
            "case",
            ["get", "here"],
            colour("--ink"),
            ["==", ["get", "kind"], "region"],
            colour("--muted"),
            colour("--body"),
          ],
          "text-halo-color": paper,
          "text-halo-width": 1.5,
        },
      },
    ],
  };
}
