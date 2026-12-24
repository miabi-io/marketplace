// internal/seo serves the same titles; a mismatch would retitle the page when the app mounts.
const SITE = 'Miabi Marketplace'

export function homeTitle(page = 1): string {
  return page > 1
    ? `Self-hosted app templates for Docker, page ${page} — ${SITE}`
    : `Self-hosted app templates for Docker — ${SITE}`
}

export const categoryTitle = (category: string) => `Self-hosted ${category} apps — ${SITE}`
export const templateTitle = (displayName: string) => `Self-host ${displayName} with Docker — ${SITE}`
export const missingTemplateTitle = `Template not found — ${SITE}`
export const missingPageTitle = `Page not found — ${SITE}`
export const aboutTitle = `About — ${SITE}`
