// Shape of a Category as returned by GET /api/v1/categories.
/**
 * @typedef {Object} Category
 * @property {string} id
 * @property {string} name
 * @property {string} slug
 */

/** Normalizes an API category so views never depend on raw response details. */
export function toCategory(raw) {
  return { id: String(raw.id), name: String(raw.name), slug: String(raw.slug) }
}
