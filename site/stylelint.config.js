export default {
  extends: ["stylelint-config-recommended"],
  // Reads the <style> blocks in Astro components.
  overrides: [{ files: ["**/*.astro"], customSyntax: "postcss-html" }],
  rules: {
    // Flags rule order, which is mostly noise.
    "no-descending-specificity": null,
  },
};
