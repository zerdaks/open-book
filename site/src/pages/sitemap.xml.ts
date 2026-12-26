// Serves /sitemap.xml, listing every page: those with data from cmd/site, and
// those written by hand.
import type { APIRoute } from "astro";
import { sitemap } from "../lib/sitemap";

export const GET: APIRoute = ({ site }) => {
  // A sitemap needs full addresses, so there is none until the site has one.
  if (!site) {
    return new Response(null, { status: 404 });
  }

  const files = [
    ...Object.keys(import.meta.glob("../data/**/*.json")),
    ...Object.keys(import.meta.glob("./*.astro")),
  ];

  return new Response(sitemap(files, site), {
    headers: { "Content-Type": "application/xml" },
  });
};
