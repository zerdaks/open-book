// @ts-check
import { satteri } from "@astrojs/markdown-satteri";
import { defineConfig } from "astro/config";

// The path GitHub Pages serves the site under. Only this line changes if the
// site gets its own domain: its base is then "/".
const base = "/open-book/";

export default defineConfig({
  base,
  // The site's public address, such as "https://example.com". While it is
  // unset, there is no sitemap and pages have no canonical link. When setting
  // it, also add this line to public/robots.txt:
  // Sitemap: https://example.com/sitemap.xml
  site: undefined,
  markdown: {
    processor: satteri({
      mdastPlugins: [
        {
          // openbook site writes links from the root, such as "/credits/".
          name: "add-base",
          link(node, ctx) {
            if (node.url.startsWith("/")) {
              ctx.setField(node, "url", base + node.url.slice(1));
            }
          },
        },
      ],
    }),
  },
});
