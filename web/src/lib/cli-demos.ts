import data from '../data/cli-demos.json';

// Captured by scripts/capture-cli-demos.py from the built binary; the browser
// tests fail when this file no longer matches what bin/explain prints.
export const tui = data.tui;
export const binaryVersion = data.binary;

export function demo(id: string) {
  const found = data.demos.find((d) => d.id === id);
  if (!found) throw new Error(`No captured CLI demo named ${id}`);
  return found;
}

const escape = (text: string) =>
  text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

// The CLI uses only bold, dim, underline and the standard green, blue and
// magenta (see AGENTS.md). Each maps to a class; anything else is dropped.
const classes: Record<string, string> = {
  '1': 'a-bold',
  '2': 'a-dim',
  '4': 'a-ul',
  '32': 'a-green',
  '34': 'a-blue',
  '35': 'a-magenta',
};

/** Turns the CLI's ANSI output into escaped HTML with styling classes. */
export function ansiToHtml(text: string) {
  let html = '';
  let open: string[] = [];
  let last = 0;
  for (const match of text.matchAll(/\x1b\[([0-9;]*)m/g)) {
    html += escape(text.slice(last, match.index));
    last = match.index! + match[0].length;
    if (open.length) html += '</span>';
    const codes = match[1].split(';');
    open = codes.every((c) => c === '' || c === '0')
      ? []
      : codes.map((c) => classes[c]).filter(Boolean);
    if (open.length) html += `<span class="${open.join(' ')}">`;
  }
  html += escape(text.slice(last));
  if (open.length) html += '</span>';
  return html;
}
