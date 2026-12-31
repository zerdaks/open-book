// Draws a place's map, small and still, on its page, and opens the full map over
// the page: a place's from its small map, or a chapter's, with every place it
// mentions marked, from its page's button. The map shows land, water and places
// in the Bible, with a scale on the full map; today's borders, countries and
// large cities show only when the reader asks. A chapter's page loads nothing
// until the reader opens its map.
import type {
  ExpressionSpecification,
  FilterSpecification,
  Map,
  MapOptions,
  StyleSpecification,
} from "maplibre-gl";
import { lineStyle, outlineFeatures, type Outline } from "../lib/outlines";
import type { Kind, Place } from "../lib/places";

const tiles = "https://tiles.openfreemap.org";

// The closest a chapter's map opens: a single place's zoom, from
// internal/mapdata/mapdata.go.
const placeZoom = 7.3;

// How much further out a small map is, to show about as much as the full one.
const smaller = 1;

const dialog = document.querySelector<HTMLDialogElement>("dialog.map");
const small = document.querySelector<HTMLElement>(".small-map");
const opener = small ?? document.querySelector<HTMLElement>(".view-map");
if (dialog && opener) addMap(dialog, opener);
if (small) addSmallMap(small);

// Draws a place's map on its page, again whenever the colours change.
function addSmallMap(small: HTMLElement) {
  const view = small.querySelector<HTMLElement>(".view");
  if (!view) return;
  let map: Map | undefined;

  async function draw(view: HTMLElement) {
    if (!map) view.textContent = "Loading the map…";
    try {
      const { library, places, here, marked } = await load();
      map?.remove();
      view.textContent = "";
      map = newMap(
        library,
        {
          container: view,
          style: style(places, marked, here?.outlines ?? [], true),
          interactive: false,
        },
        marked,
        smaller,
      );
    } catch {
      view.textContent = "The map could not be loaded.";
    }
  }

  const redraw = () => draw(view);
  redraw();
  new MutationObserver(redraw).observe(document.documentElement, {
    attributeFilter: ["data-theme"],
  });
  matchMedia("(prefers-color-scheme: dark)").addEventListener("change", redraw);
}

function addMap(dialog: HTMLDialogElement, opener: HTMLElement) {
  const view = dialog.querySelector<HTMLElement>(".view");
  const modern = dialog.querySelector<HTMLButtonElement>(".modern");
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
    const positions = outlineButtons
      .filter((button) => button.getAttribute("aria-pressed") === "true")
      .map((button) => Number(button.dataset.position));
    return ["in", ["get", "position"], ["literal", positions]];
  }

  async function draw(view: HTMLElement) {
    view.textContent = "Loading the map…";
    try {
      const { library, places, here, marked } = await load();
      // The reader may have closed the map meanwhile.
      if (!dialog.open || map) return;

      view.textContent = "";
      const outlines = here?.outlines ?? [];
      outlineButtons = outlines.map(outlineButton);
      if (outlineButtons.length > 0) view.after(outlineList(outlineButtons));
      map = newMap(
        library,
        {
          container: view,
          style: style(places, marked, outlines, shownOutlines()),
          maxZoom: 13,
          dragRotate: false,
          pitchWithRotate: false,
          touchPitch: false,
        },
        marked,
      );
      const { lng, lat } = map.getCenter();
      start = { center: [lng, lat], zoom: map.getZoom() };
      map.touchZoomRotate.disableRotation();
      map.keyboard.disableRotation();
      map.addControl(
        new library.ScaleControl({ maxWidth: 120, unit: "metric" }),
        "bottom-left",
      );
      showModern(modern?.getAttribute("aria-pressed") === "true");
    } catch {
      view.textContent = "The map could not be loaded.";
    }
  }

  opener.addEventListener("click", (event) => {
    // The credit on a small map has links of its own.
    if ((event.target as Element).closest("a")) return;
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
    dialog.querySelector(".outlines")?.remove();
    outlineButtons = [];
    map?.remove();
    map = undefined;
  });
}

type Library = typeof import("maplibre-gl");

// Loads the map library and the places, with the page's own place, if it is a
// place's page, and the places to mark.
async function load() {
  const [library, { default: worker }, { default: css }, response] =
    await Promise.all([
      import("maplibre-gl"),
      import("maplibre-gl/dist/maplibre-gl-worker.mjs?url"),
      import("maplibre-gl/dist/maplibre-gl.css?url"),
      fetch(`${import.meta.env.BASE_URL}places.json`),
    ]);
  const places: Place[] = await response.json();
  await addStylesheet(css);
  library.setWorkerUrl(worker);
  const here = places.find((place) => place.href === location.pathname);
  const marked = here
    ? [here]
    : places.filter((place) => place.chapters?.includes(location.pathname));
  if (marked.length === 0) throw new Error("no place here is on the map");
  return { library, places, here, marked };
}

// Returns a map with the dots its style uses. A map of one place, a place's or a
// chapter's, opens centred on the place, at the zoom the build gave it, or fitted
// to the corners it gave, which the map takes as longitude and latitude. A map of
// several opens fitted to them.
function newMap(
  library: Library,
  options: MapOptions,
  marked: Place[],
  further = 0,
): Map {
  const [latitude, longitude] = marked[0].coordinate_location;
  const only = marked.length === 1 ? marked[0] : undefined;
  const corners = only ? only.view?.bounds : boundsOf(marked);
  const map = new library.Map({
    ...options,
    center: [longitude, latitude],
    zoom: only?.view?.zoom && only.view.zoom - further,
    ...(corners && {
      bounds: [
        [corners[0][1], corners[0][0]],
        [corners[1][1], corners[1][0]],
      ],
      fitBoundsOptions: {
        padding: 48 / 2 ** further,
        ...(!only && { maxZoom: placeZoom }),
      },
    }),
    attributionControl: { compact: false },
  });
  map.once("styledata", () => {
    for (const [kind, name] of Object.entries(dotColours)) {
      const size = kind === "other" ? 3.5 : 5;
      map.addImage(`dot-${kind}`, dot(colour(name), size), { pixelRatio: 2 });
    }
  });
  return map;
}

// Returns the south-west and north-east corners around the places.
function boundsOf(places: Place[]): [[number, number], [number, number]] {
  const latitudes = places.map((place) => place.coordinate_location[0]);
  const longitudes = places.map((place) => place.coordinate_location[1]);
  return [
    [Math.min(...latitudes), Math.min(...longitudes)],
    [Math.max(...latitudes), Math.max(...longitudes)],
  ];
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
function outlineButton(
  { label }: Outline,
  position: number,
): HTMLButtonElement {
  const { dash, width } = lineStyle(position);
  const button = document.createElement("button");
  button.type = "button";
  button.setAttribute("aria-pressed", "true");
  button.dataset.position = String(position);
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

// Draws the dot beside a name, of the given radius. It is an image so that the
// two are hidden together where names would overlap.
function dot(colour: string, radius: number): ImageData {
  const pen = new OffscreenCanvas(12, 12).getContext("2d");
  if (!pen) return new ImageData(12, 12);
  pen.fillStyle = colour;
  pen.arc(6, 6, radius, 0, 2 * Math.PI);
  pen.fill();
  return pen.getImageData(0, 0, 12, 12);
}

// The count above which a place's name is larger.
const muchNamed = 100;

// The number of verses that name a place, for ranking its name: none ranks
// last.
const verses: ExpressionSpecification = ["coalesce", ["get", "verse_count"], 0];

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
  marked: Place[],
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
              coordinates: [
                place.coordinate_location[1],
                place.coordinate_location[0],
              ],
            },
            properties: {
              name: place.name,
              kind: place.kind,
              here: marked.includes(place),
              verse_count: place.verse_count,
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
          "circle-color": colour("--places"),
          "circle-radius": 3.5,
          "circle-stroke-color": paper,
          "circle-stroke-width": 1,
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
            ["concat", "dot-", ["get", "kind"]],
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
            "case",
            // On a chapter's map, another marked place can be at a region's
            // point, as Babylon is at Shinar's.
            ["all", ["get", "here"], isUnmarked],
            [
              "literal",
              ["center", [0, 0], "bottom", [0, -1.4], "top", [0, 1.4]],
            ],
            [
              "match",
              ["get", "kind"],
              ["region", "water"],
              ["literal", ["center", [0, 0]]],
              [
                "literal",
                ["left", [0.8, 0], "right", [-0.8, 0], "top", [0, 0.7]],
              ],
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
