// Progress and quiz behaviour. Everything is optional: without JavaScript the
// guides show their questions with the answers, and no progress is shown.
import {
  PROGRESS_KEY,
  type GuideRef,
  type ProgressRecord,
  nextUp,
  parseRecords,
  statusLabel,
  statusOf,
  summarize,
  updateRecord,
} from '../lib/progress';

let memory: ProgressRecord[] = [];
let storageOk = true;
// True once a write failed: the in-memory list is then newer than storage.
let unsaved = false;

function read(): ProgressRecord[] {
  if (unsaved) return memory;
  try {
    const records = parseRecords(localStorage.getItem(PROGRESS_KEY));
    storageOk = true;
    return records;
  } catch {
    // Blocked or damaged storage: keep this visit's progress in memory only.
    storageOk = false;
    return memory;
  }
}

function write(records: ProgressRecord[]) {
  memory = records;
  try {
    localStorage.setItem(PROGRESS_KEY, JSON.stringify(records));
    storageOk = true;
    unsaved = false;
  } catch {
    storageOk = false;
    unsaved = true;
  }
}

function change(id: string, changes: Partial<Omit<ProgressRecord, 'id'>>) {
  write(updateRecord(read(), id, changes));
  render();
}

type PageData = {
  guides: GuideRef[];
  series: { id: string; title: string }[];
};
const data: PageData | null = (() => {
  const el = document.getElementById('progress-data');
  return el ? (JSON.parse(el.textContent ?? '{}') as PageData) : null;
})();

const $ = <T extends HTMLElement>(sel: string, root: ParentNode = document) =>
  root.querySelector<T>(sel);
const $$ = <T extends HTMLElement>(
  sel: string,
  root: ParentNode = document,
) => [...root.querySelectorAll<T>(sel)];

// A result is an icon, a label and a sentence, so it does not rely on colour.
function showResult(
  box: HTMLElement,
  state: 'correct' | 'pass' | 'incorrect' | 'retry',
  label: string,
  text: string,
) {
  const icons = { correct: '✓', pass: '✓', incorrect: '✕', retry: '!' };
  box.replaceChildren();
  const icon = document.createElement('span');
  icon.className = 'result-icon';
  icon.setAttribute('aria-hidden', 'true');
  icon.textContent = icons[state];
  const words = document.createElement('p');
  const strong = document.createElement('strong');
  strong.textContent = label;
  words.append(strong, ' ', text);
  box.append(icon, words);
  box.dataset.state = state;
}

function render() {
  const records = read();
  $$('[data-storage-warning]').forEach((el) => (el.hidden = storageOk));
  $$('[data-guide-status]').forEach((el) => {
    const status = statusOf(
      records.find((r) => r.id === el.dataset.guideStatus),
    );
    el.textContent = statusLabel[status];
    el.dataset.status = status;
  });
  renderGuide(records);
  if (data) renderSummary(data, records);
}

function renderGuide(records: ProgressRecord[]) {
  const page = $('[data-guide]');
  const box = page && $('[data-completion-message]', page);
  if (!page || !box) return;
  const record = records.find((r) => r.id === page.dataset.guide);
  $<HTMLInputElement>('[data-confirm]', page)!.checked = !!record?.confirmed;
  if (statusOf(record) === 'complete')
    showResult(
      box,
      'pass',
      'Lesson complete.',
      'You passed the quiz and read the guide.',
    );
  else if (record?.passed)
    showResult(
      box,
      'retry',
      'Quiz passed.',
      'Tick the box to mark the guide as read.',
    );
  else if (record?.confirmed)
    showResult(
      box,
      'retry',
      'Marked as read.',
      'Pass the quiz to complete the lesson.',
    );
  else {
    box.replaceChildren();
    delete box.dataset.state;
  }
}

function renderSummary(d: PageData, records: ProgressRecord[]) {
  const s = summarize(d.guides, records);
  $$('[data-completed-count]').forEach(
    (el) => (el.textContent = String(s.complete.length)),
  );
  $$('[data-progress-bar]').forEach(
    (el) => (el.style.width = `${(s.complete.length / s.total) * 100}%`),
  );
  const note = $('[data-in-progress-note]');
  if (note)
    note.textContent = s.inProgress.length
      ? ` · ${s.inProgress.length} in progress`
      : '';
  const more = $('[data-progress-more]');
  if (more) more.hidden = s.complete.length === 0;

  const next = nextUp(d.guides, records, 3);
  const link = $<HTMLAnchorElement>('[data-continue]');
  if (link) {
    link.hidden = next.length === 0;
    if (next[0]) {
      link.href = `/learn/${next[0].id}/`;
      link.textContent = `${s.inProgress.length ? 'Continue' : 'Start'}: ${next[0].title} →`;
    }
  }
  const path = $('[data-path-list]');
  if (path) {
    path.replaceChildren(
      ...next.map((g) => {
        const li = document.createElement('li');
        li.className = 'command-card path-card';
        const h = document.createElement('h3');
        const a = document.createElement('a');
        a.href = `/learn/${g.id}/`;
        a.textContent = g.title;
        h.append(a);
        const p = document.createElement('p');
        p.textContent = g.summary;
        const small = document.createElement('small');
        small.textContent = `About ${g.minutes} minutes · ${statusLabel[s.status(g.id)]}`;
        li.append(h, p, small);
        return li;
      }),
    );
  }
  for (const el of $$('[data-series-progress]')) {
    const inSeries = d.guides.filter(
      (g) => g.series === el.dataset.seriesProgress,
    );
    const done = inSeries.filter((g) => s.status(g.id) === 'complete').length;
    el.textContent = `${done} of ${inSeries.length} complete`;
  }
  const list = $('[data-completed-list]');
  if (list) {
    list.replaceChildren();
    for (const series of d.series) {
      const done = s.complete.filter((g) => g.series === series.id);
      if (!done.length) continue;
      const li = document.createElement('li');
      const strong = document.createElement('strong');
      strong.textContent = series.title;
      const ul = document.createElement('ul');
      for (const g of done) {
        const item = document.createElement('li');
        const a = document.createElement('a');
        a.href = `/learn/${g.id}/`;
        a.textContent = g.title;
        item.append('✓ ', a);
        ul.append(item);
      }
      li.append(strong, ul);
      list.append(li);
    }
  }
}

// Reorder a question's answers at random and clear the selection.
function shuffle(question: HTMLElement) {
  const labels = $$('label', question);
  for (let i = labels.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [labels[i], labels[j]] = [labels[j], labels[i]];
  }
  const anchor = $('[data-question-feedback]', question);
  for (const label of labels) {
    $<HTMLInputElement>('input', label)!.checked = false;
    label.classList.remove('is-correct');
    question.insertBefore(label, anchor);
  }
}

function setupQuiz() {
  const page = $('[data-guide]');
  const form = $<HTMLFormElement>('[data-quiz]');
  if (!page || !form) return;
  form.hidden = false;
  $('[data-quiz-fallback]')?.setAttribute('hidden', '');
  $$('[data-question]', form).forEach(shuffle);
  form.addEventListener('change', (event) => {
    const q = (event.target as HTMLElement).closest<HTMLElement>(
      '[data-question]',
    );
    if (q?.dataset.state) q.classList.add('is-stale');
  });
  form.addEventListener('submit', (event) => {
    event.preventDefault();
    const responses = new FormData(form);
    const questions = $$('[data-question]', form);
    // Say which questions are still open, instead of the browser's own bubble.
    const open = questions.filter((_, i) => !responses.has(`answer-${i}`));
    questions.forEach((q) => q.classList.toggle('is-open', open.includes(q)));
    const feedback = $('[data-quiz-feedback]', form)!;
    if (open.length) {
      showResult(
        feedback,
        'retry',
        'Answer every question first.',
        `${open.length} left.`,
      );
      $<HTMLInputElement>('input', open[0])!.focus();
      return;
    }
    let correct = 0;
    questions.forEach((q, i) => {
      const ok = responses.get(`answer-${i}`) === 'correct';
      if (ok) correct++;
      showResult(
        $('[data-question-feedback]', q)!,
        ok ? 'correct' : 'incorrect',
        ok ? 'Correct.' : 'Not quite.',
        q.dataset.why ?? '',
      );
      q.dataset.state = ok ? 'correct' : 'incorrect';
      q.classList.remove('is-stale');
      // A wrong answer gets a fresh order and no selection.
      if (!ok) shuffle(q);
      else
        $$('label', q).forEach((l) =>
          l.classList.toggle(
            'is-correct',
            $<HTMLInputElement>('input', l)!.checked,
          ),
        );
    });
    const score = `${correct} of ${questions.length} correct.`;
    if (correct === questions.length) {
      change(page.dataset.guide!, { passed: true });
      showResult(feedback, 'pass', 'Quiz passed.', score);
    } else {
      showResult(
        feedback,
        'retry',
        score,
        'Read the explanations, then try the wrong ones again.',
      );
    }
  });
  $<HTMLInputElement>('[data-confirm]', page)!.addEventListener(
    'change',
    (event) =>
      change(page.dataset.guide!, {
        confirmed: (event.target as HTMLInputElement).checked,
      }),
  );
}

setupQuiz();
render();
window.addEventListener('storage', (e) => {
  if (e.key === PROGRESS_KEY) render();
});
export {};
