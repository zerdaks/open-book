// @ts-check
import { satteri } from "@astrojs/markdown-satteri";
import { defineConfig } from "astro/config";

// The path the site is served under: its domain's root.
const base = "/";

export default defineConfig({
  base,
  // The public address, without the base.
  site: "https://openbookbible.org",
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
