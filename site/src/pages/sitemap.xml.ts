// Serves /sitemap.xml, listing every page openbook site writes. The other files
// in this folder are generated; this one is written by hand.
import type { APIRoute } from "astro";
import { sitemap } from "../lib/sitemap";

export const GET: APIRoute = ({ site }) => {
  // A sitemap needs full addresses, so there is none until the site has one.
  if (!site) {
    return new Response(null, { status: 404 });
  }

  const files = Object.keys(import.meta.glob("./**/*.md"));

  return new Response(sitemap(files, site), {
    headers: { "Content-Type": "application/xml" },
  });
};
