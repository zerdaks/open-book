// @ts-check
import { satteri } from "@astrojs/markdown-satteri";
import { defineConfig } from "astro/config";

// The path GitHub Pages serves the site under.
const base = "/open-book/";

export default defineConfig({
  base,
  // The public address, without the base. If the site gets its own domain, set
  // it here, change base to "/" and add the sitemap to public/robots.txt, which
  // crawlers only read at a domain's root.
  site: "https://zerdaks.github.io",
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
