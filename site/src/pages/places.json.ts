// Serves /places.json, the places every map shows. Like sitemap.xml.ts, this
// file is written by hand.
import type { APIRoute } from "astro";
import landmarks from "../data/landmarks.json";
import { places, type Place, type PlacePage } from "../lib/places";
import { pageAddress } from "../lib/sitemap";

export const GET: APIRoute = () => {
  const files = import.meta.glob<PlacePage>("./places/*.md", {
    eager: true,
    import: "frontmatter",
  });
  const pages = Object.fromEntries(
    Object.entries(files).map(([file, page]) => [pageAddress(file), page]),
  );

  return Response.json(places(pages, landmarks as Place[]));
};
