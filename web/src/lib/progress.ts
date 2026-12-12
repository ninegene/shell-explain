// Lesson progress, kept in the browser. Pure functions only (no DOM), so they
// run in the Node tests and in the page script. A guide is complete when its
// quiz was passed and the learner confirmed they read it.

export type ProgressRecord = {
  id: string;
  confirmed: boolean;
  passed: boolean;
};
export type Status = 'complete' | 'in-progress' | 'not-started';
export type GuideRef = {
  id: string;
  title: string;
  series: string;
  summary: string;
  minutes: number;
};

export const PROGRESS_KEY = 'shell-explain.progress.v1';

export function validRecord(record: unknown): record is ProgressRecord {
  if (!record || typeof record !== 'object') return false;
  const r = record as Record<string, unknown>;
  return (
    typeof r.id === 'string' &&
    /^[a-z0-9-]{1,120}$/.test(r.id) &&
    typeof r.confirmed === 'boolean' &&
    typeof r.passed === 'boolean'
  );
}

// Parse what was stored. Anything that is not a list of valid records throws,
// so a damaged value is never half-used.
export function parseRecords(text: string | null): ProgressRecord[] {
  if (!text) return [];
  const parsed: unknown = JSON.parse(text);
  if (!Array.isArray(parsed) || !parsed.every(validRecord)) {
    throw new Error('Invalid saved progress');
  }
  return mergeRecords([], parsed);
}

// One record per guide. A flag that is true in either list stays true.
export function mergeRecords(
  existing: ProgressRecord[],
  incoming: ProgressRecord[],
): ProgressRecord[] {
  const merged = new Map<string, ProgressRecord>();
  for (const record of [...existing, ...incoming]) {
    const prior = merged.get(record.id);
    merged.set(record.id, {
      id: record.id,
      confirmed: record.confirmed || !!prior?.confirmed,
      passed: record.passed || !!prior?.passed,
    });
  }
  return [...merged.values()];
}

export function updateRecord(
  records: ProgressRecord[],
  id: string,
  changes: Partial<Omit<ProgressRecord, 'id'>>,
): ProgressRecord[] {
  const prior = records.find((r) => r.id === id);
  const next = {
    id,
    confirmed: prior?.confirmed ?? false,
    passed: prior?.passed ?? false,
    ...changes,
  };
  return [...records.filter((r) => r.id !== id), next];
}

export function statusOf(record: ProgressRecord | undefined): Status {
  if (record?.confirmed && record.passed) return 'complete';
  if (record?.confirmed || record?.passed) return 'in-progress';
  return 'not-started';
}

export const statusLabel: Record<Status, string> = {
  complete: 'Complete ✓',
  'in-progress': 'In progress',
  'not-started': 'Not started',
};

export function summarize(guides: GuideRef[], records: ProgressRecord[]) {
  const status = (id: string) => statusOf(records.find((r) => r.id === id));
  const complete = guides.filter((g) => status(g.id) === 'complete');
  const inProgress = guides.filter((g) => status(g.id) === 'in-progress');
  return { complete, inProgress, total: guides.length, status };
}

// The lessons to read next: those already started come first, then the rest in
// reading order. Complete guides are left out.
export function nextUp(
  guides: GuideRef[],
  records: ProgressRecord[],
  limit = 3,
): GuideRef[] {
  const { status } = summarize(guides, records);
  const started = guides.filter((g) => status(g.id) === 'in-progress');
  const fresh = guides.filter((g) => status(g.id) === 'not-started');
  return [...started, ...fresh].slice(0, limit);
}
