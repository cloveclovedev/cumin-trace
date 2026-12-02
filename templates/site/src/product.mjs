// The changes of a product to the site (CTR-SITE-017): site/custom.css and
// site/config.mjs of the repository. Both may be missing. The site reads them
// where they are, so a product never changes a file of the site template.
import { existsSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

// The settings of Starlight that the site template sets for its requirements
// (CTR-SITE-011, CTR-SITE-012, CTR-SITE-013, CTR-SITE-014).
const own = ["title", "locales", "defaultLocale", "sidebar", "customCss"];

// customCss returns the style sheet of the product as a list for customCss of
// Starlight. It is empty when the product has none.
export function customCss(root) {
  const file = join(root, "site", "custom.css");
  return existsSync(file) ? [file] : [];
}

// productConfig returns the settings of Starlight that the product adds. It
// throws for a value that is no object, and for a setting that the site
// template sets, so that the product does not break a requirement unseen.
export async function productConfig(root) {
  const file = join(root, "site", "config.mjs");
  if (!existsSync(file)) return {};
  const config = (await import(pathToFileURL(file).href)).default;
  if (config === null || typeof config !== "object" || Array.isArray(config)) {
    throw new Error("site/config.mjs: the default export is no object");
  }
  for (const name of own) {
    if (name in config) throw new Error(`site/config.mjs: cumin-trace sets ${name}; remove it`);
  }
  if ("head" in config && !Array.isArray(config.head)) throw new Error("site/config.mjs: head is no array");
  return config;
}
