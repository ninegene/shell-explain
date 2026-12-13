import { getCollection } from 'astro:content';
import catalog from '../data/catalog.json';

export const revision = catalog.revision;
// Implementation labels come from the Go registry exported with the catalog.
export const labels: Record<string, string> = Object.fromEntries(
  catalog.implementations.map((i: { id: string; label: string }) => [
    i.id,
    i.label,
  ]),
);
export async function commands() {
  // Default order: popularity tier (1 = most used), then name. Mirrors
  // catalog.ComparePopularity in Go; the id comparison is by code unit so it
  // matches Go's byte order.
  return (await getCollection('commands')).sort(
    (a, b) =>
      a.data.popularity - b.data.popularity ||
      (a.id < b.id ? -1 : a.id > b.id ? 1 : 0),
  );
}
