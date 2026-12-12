// Small line icons for the series tiles on the home page. Decorative only:
// each is drawn inside an element marked aria-hidden.
const icons: Record<string, string> = {
  'how-a-computer-works':
    '<rect x="6" y="6" width="12" height="12" rx="2"/><path d="M9 2v4M15 2v4M9 18v4M15 18v4M2 9h4M2 15h4M18 9h4M18 15h4"/>',
  'terminal-shell-commands':
    '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="m7 10 3 2-3 2M12 15h5"/>',
  'why-so-many-versions':
    '<circle cx="6" cy="5" r="2"/><circle cx="6" cy="19" r="2"/><circle cx="18" cy="9" r="2"/><path d="M6 7v10M18 11c0 4-6 3-12 6"/>',
  'getting-things-done':
    '<circle cx="12" cy="12" r="9"/><path d="m8 12 3 3 5-6"/>',
};
const fallback = '<circle cx="12" cy="12" r="9"/>';

export function seriesIcon(id: string): string {
  return `<svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">${icons[id] ?? fallback}</svg>`;
}
