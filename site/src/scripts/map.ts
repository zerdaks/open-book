// Opens a place's map over its page, from the page's link to OpenStreetMap,
// which still works without this script. The map shows land, water and places
// in the Bible only. Nothing is loaded until the reader opens it.
import type { Map, StyleSpecification } from "maplibre-gl";
import type { Place } from "../lib/places";

const tiles = "https://tiles.openfreemap.org";

const dialog = document.querySelector<HTMLDialogElement>("dialog.map");
const link = document.querySelector<HTMLAnchorElement>(
  '.entry a[href^="https://www.openstreetmap.org/"]',
);
if (dialog && link) addMap(dialog, link);

function addMap(dialog: HTMLDialogElement, link: HTMLAnchorElement) {
  const view = dialog.querySelector<HTMLElement>(".view");
  if (!view) return;
  let map: Map | undefined;

  async function draw(view: HTMLElement) {
    view.textContent = "Loading the map…";
    try {
      const [library, { default: worker }, { default: css }, response] =
        await Promise.all([
          import("maplibre-gl"),
          import("maplibre-gl/dist/maplibre-gl-worker.mjs?url"),
          import("maplibre-gl/dist/maplibre-gl.css?url"),
          fetch(`${import.meta.env.BASE_URL}places.json`),
        ]);
      const places: Place[] = await response.json();
      await addStylesheet(css);
      const here = places.find((place) => place.href === location.pathname);
      if (!here) throw new Error("this place is not on the map");
      // The reader may have closed the map meanwhile.
      if (!dialog.open || map) return;

      view.textContent = "";
      library.setWorkerUrl(worker);
      const [latitude, longitude] = here.coordinates;
      map = new library.Map({
        container: view,
        style: style(places, here),
        center: [longitude, latitude],
        zoom: zoom(places, here),
        maxZoom: 13,
        dragRotate: false,
        pitchWithRotate: false,
        touchPitch: false,
        attributionControl: { compact: false },
      });
      map.touchZoomRotate.disableRotation();
      map.keyboard.disableRotation();
      map.once("styledata", () =>
        map?.addImage("dot", dot(colour("--muted")), { pixelRatio: 2 }),
      );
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
  on(".in", () => map?.zoomIn());
  on(".out", () => map?.zoomOut());
  on(".close", () => dialog.close());
  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) dialog.close();
  });
  dialog.addEventListener("close", () => {
    map?.remove();
    map = undefined;
  });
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
  return here.kind === "town" && near.length > 4 ? 7.3 : 5;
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

// Draws the dot beside a name, an image so that the two are hidden together
// where names would overlap.
function dot(colour: string): ImageData {
  const pen = new OffscreenCanvas(12, 12).getContext("2d");
  if (!pen) return new ImageData(12, 12);
  pen.fillStyle = colour;
  pen.arc(6, 6, 5, 0, 2 * Math.PI);
  pen.fill();
  return pen.getImageData(0, 0, 12, 12);
}

function style(places: Place[], here: Place): StyleSpecification {
  const paper = colour("--paper");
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
              kind: place === here ? `this ${place.kind}` : place.kind,
            },
          })),
        },
      },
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
        id: "this-place",
        type: "circle",
        source: "places",
        filter: ["==", ["get", "kind"], "this town"],
        paint: {
          "circle-color": colour("--places"),
          "circle-radius": 6,
          "circle-stroke-color": paper,
          "circle-stroke-width": 1.5,
        },
      },
      {
        id: "names",
        type: "symbol",
        source: "places",
        layout: {
          // Where names would overlap, the first of these shows.
          "symbol-sort-key": [
            "match",
            ["get", "kind"],
            ["this town", "this region"],
            0,
            "water",
            1,
            "town",
            2,
            3,
          ],
          "icon-image": ["match", ["get", "kind"], "town", "dot", ""],
          "text-field": ["get", "name"],
          "text-font": [
            "match",
            ["get", "kind"],
            "water",
            ["literal", ["Noto Sans Italic"]],
            ["literal", ["Noto Sans Regular"]],
          ],
          "text-size": [
            "match",
            ["get", "kind"],
            ["this town", "this region"],
            15,
            11.5,
          ],
          "text-letter-spacing": [
            "match",
            ["get", "kind"],
            ["region", "this region"],
            0.15,
            0,
          ],
          "text-variable-anchor-offset": [
            "match",
            ["get", "kind"],
            ["town", "this town"],
            [
              "literal",
              ["left", [0.8, 0], "right", [-0.8, 0], "top", [0, 0.7]],
            ],
            ["literal", ["center", [0, 0]]],
          ],
        },
        paint: {
          "text-color": [
            "match",
            ["get", "kind"],
            ["this town", "this region"],
            colour("--ink"),
            "town",
            colour("--body"),
            colour("--muted"),
          ],
          "text-halo-color": paper,
          "text-halo-width": 1.5,
        },
      },
    ],
  };
}
