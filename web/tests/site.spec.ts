import { test, expect, type Locator } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { guideTerms, termReferences } from '../src/data/guide-term-help';

const binary = fileURLToPath(new URL('../../bin/explain', import.meta.url));
const catalog = JSON.parse(
  readFileSync(new URL('../src/data/catalog.json', import.meta.url), 'utf8'),
);

// Number of code blocks a page for entry/implementation shows (common + variant).
function codeBlockCount(id: string, implementation: string) {
  const entry = catalog.entries.find((e: { id: string }) => e.id === id);
  return entry.sections
    .filter(
      (s: { implementation: string }) =>
        s.implementation === 'common' || s.implementation === implementation,
    )
    .reduce((n: number, s: { code: string[] }) => n + s.code.length, 0);
}

test('search, aliases, tags, implementation filter, and empty state', async ({
  page,
}) => {
  const errors: string[] = [];
  page.on('pageerror', (e) => errors.push(e.message));
  await page.goto('/commands/');
  await expect(page.locator('[data-entry]:visible')).toHaveCount(
    catalog.entries.length,
  );
  await page.getByLabel('Find a command or a use case').fill('ggrep');
  await expect(page.locator('[data-entry]:visible')).toHaveCount(1);
  await expect(page.getByRole('status')).toHaveText('1 command');
  await expect(page).toHaveURL(/q=ggrep/);
  await page.reload();
  await expect(page.getByLabel('Find a command or a use case')).toHaveValue(
    'ggrep',
  );
  await page.getByLabel('Implementation coverage').selectOption('bash');
  await expect(page.locator('#no-results')).toBeVisible();
  await page.getByLabel('Find a command or a use case').fill('');
  await expect(page.locator('[data-entry]:visible')).toHaveCount(
    catalog.entries.filter((e: { implementations: string[] }) =>
      e.implementations.includes('bash'),
    ).length,
  );
  await page.getByLabel('Implementation coverage').selectOption('');
  await page.getByLabel('Find a command or a use case').fill('search logs');
  await expect(page.locator('[data-entry]:visible')).toHaveCount(1);
  await page.getByRole('link', { name: '#logs', exact: true }).click();
  await expect(
    page.getByRole('heading', { name: '#logs', exact: true }),
  ).toBeVisible();
  await expect(page.locator('[data-entry]:visible')).toHaveCount(
    catalog.entries.filter((e: { tags: string[] }) => e.tags.includes('logs'))
      .length,
  );
  expect(errors).toEqual([]);
});

test('?order=popularity gives popularity order, then alphabetical', async ({
  page,
}) => {
  await page.goto('/commands/?order=popularity');
  const shown = await page
    .locator('[data-entry] h2 a')
    .evaluateAll((links) => links.map((a) => a.textContent));
  const expected = [...catalog.entries]
    .sort(
      (
        a: { popularity: number; id: string },
        b: { popularity: number; id: string },
      ) => a.popularity - b.popularity || (a.id < b.id ? -1 : 1),
    )
    .map((e: { id: string }) => e.id);
  expect(shown).toEqual(expected);
  // Spot-check the tiers: everyday commands first, rare ones last.
  const tier = (id: string) =>
    catalog.entries.find((e: { id: string }) => e.id === id).popularity;
  expect(tier(shown[0]!)).toBe(1);
  expect(tier(shown[shown.length - 1]!)).toBe(5);
  expect(shown.indexOf('git')).toBeLessThan(shown.indexOf('awk'));
  expect(shown.indexOf('awk')).toBeLessThan(shown.indexOf('chroot'));
});

test('default command order is shuffled, favours popular commands and can be fixed', async ({
  page,
  browser,
}) => {
  const ids = (p: typeof page) =>
    p
      .locator('[data-entry] h2 a')
      .evaluateAll((links) => links.map((a) => a.textContent));
  const tier = (id: string) =>
    catalog.entries.find((e: { id: string }) => e.id === id).popularity;
  const fixed = [...catalog.entries]
    .sort(
      (
        a: { popularity: number; id: string },
        b: { popularity: number; id: string },
      ) => a.popularity - b.popularity || (a.id < b.id ? -1 : 1),
    )
    .map((e: { id: string }) => e.id);

  // A seed makes the browser shuffle repeatable.
  await page.goto('/commands/?seed=1');
  const one = await ids(page);
  await page.goto('/commands/?seed=1');
  expect(await ids(page)).toEqual(one);
  await page.goto('/commands/?seed=2');
  const two = await ids(page);
  expect(two).not.toEqual(one);
  // Same cards, different order, not the fixed one.
  expect([...one].sort()).toEqual([...fixed].sort());
  expect(one).not.toEqual(fixed);
  // Popular commands tend to come first: the first 20 are far more popular
  // than the list on average, for these fixed seeds.
  const mean = (list: string[]) =>
    list.reduce((sum, id) => sum + tier(id), 0) / list.length;
  expect(mean(one.slice(0, 20) as string[])).toBeLessThan(mean(fixed) - 0.8);
  expect(mean(two.slice(0, 20) as string[])).toBeLessThan(mean(fixed) - 0.8);
  // Without a seed, views differ from each other.
  const orders = new Set<string>();
  for (let i = 0; i < 3; i++) {
    await page.goto('/commands/');
    orders.add((await ids(page)).join(' '));
  }
  expect(orders.size).toBeGreaterThan(1);

  // The toggle switches to the fixed order and back, keeping the search.
  await page.goto('/commands/?seed=1&q=files');
  await page.getByRole('link', { name: 'Sort by popularity' }).click();
  await expect(page).toHaveURL(/order=popularity/);
  await expect(page).toHaveURL(/q=files/);
  await expect(page.locator('[data-order-text]')).toHaveText(
    'Sorted by popularity, then name.',
  );
  await page.getByRole('link', { name: 'Shuffle' }).click();
  await expect(page).not.toHaveURL(/order=popularity/);

  // Tag pages shuffle too, and ?order=popularity is the fixed order there.
  await page.goto('/tags/logs/?order=popularity');
  const tagFixed = await ids(page);
  expect(tagFixed).toEqual(fixed.filter((id) => tagFixed.includes(id)));

  // Without JavaScript the list is the fixed order and nothing is hidden.
  const plain = await browser.newContext({ javaScriptEnabled: false });
  const noJs = await plain.newPage();
  await noJs.goto(new URL('/commands/', page.url()).href);
  expect(await ids(noJs)).toEqual(fixed);
  await expect(noJs.locator('[data-entry]').first()).toBeVisible();
  await plain.close();
});

test('command grid is visible and positioned consistently in both orders', async ({
  page,
}) => {
  await page.goto('/commands/', { waitUntil: 'commit' });
  // The grid is never painted in the wrong order: it is hidden (but keeps its
  // space) until the shuffle has run, and always visible once the page is loaded.
  await page.waitForLoadState('load');
  await expect(page.locator('html.shuffle-pending')).toHaveCount(0);
  await expect(page.locator('.command-grid')).toBeVisible();
  const box = await page.locator('.command-grid').boundingBox();
  await page.goto('/commands/?order=popularity');
  const fixedBox = await page.locator('.command-grid').boundingBox();
  expect(box?.y).toBe(fixedBox?.y);
  // Card heights vary with their content and shuffled row pairings.
  expect(box?.height).toBeGreaterThan(0);
  expect(fixedBox?.height).toBeGreaterThan(0);
});

test('search also finds guides and glossary words', async ({ page }) => {
  const errors: string[] = [];
  page.on('pageerror', (e) => errors.push(e.message));
  await page.goto('/commands/');
  const query = page.getByLabel('Find a command or a use case');
  // Nothing from the learning content shows until someone types.
  await expect(page.locator('[data-learn]:visible')).toHaveCount(0);
  await expect(page.locator('[data-learn-results]')).toBeHidden();

  await query.fill('stderr');
  // A guide is found by its own text and by the glossary words that link to it.
  const guideHits = catalog.guides.filter(
    (g: {
      id: string;
      title: string;
      subtitle: string;
      summary: string;
      tags: string[];
    }) =>
      [
        g.title,
        g.subtitle,
        g.summary,
        ...g.tags,
        ...catalog.glossary.terms
          .filter((t: { guides: string[] }) => t.guides.includes(g.id))
          .map((t: { term: string }) => t.term),
      ]
        .join(' ')
        .toLowerCase()
        .includes('stderr'),
  ).length;
  expect(guideHits).toBeGreaterThan(0);
  await expect(page.locator('[data-learn="guide"]:visible')).toHaveCount(
    guideHits,
  );
  const word = page.locator('[data-learn="term"]:visible a', {
    hasText: 'stderr',
  });
  await expect(word.first()).toHaveAttribute('href', '/learn/glossary/#stderr');
  await expect(
    page.locator('[data-learn="guide"]:visible a').first(),
  ).toHaveAttribute('href', /^\/learn\/[a-z-]+\/$/);

  // A broad query previews three results, then expands and collapses them.
  await query.fill('e');
  const hits = page.locator('[data-learn]:visible');
  await expect(hits).toHaveCount(3);
  const more = page.locator('#learn-more');
  await expect(more).toHaveAttribute('aria-expanded', 'false');
  await more.click();
  await expect(more).toHaveAttribute('aria-expanded', 'true');
  expect(await hits.count()).toBeGreaterThan(3);
  await more.click();
  await expect(hits).toHaveCount(3);
  await expect(more).toHaveAttribute('aria-expanded', 'false');

  // Choosing an implementation hides them: they are not implementation-specific.
  await query.fill('stderr');
  await page.getByLabel('Implementation coverage').selectOption('gnu');
  await expect(page.locator('[data-learn]:visible')).toHaveCount(0);
  await page.getByLabel('Implementation coverage').selectOption('');

  // The empty state appears only when nothing at all matches.
  await query.fill('zzzzqqqq');
  await expect(page.locator('#no-results')).toBeVisible();
  await query.fill('pipe');
  await expect(page.locator('#no-results')).toBeHidden();
  await expect(page.locator('[data-learn]:visible').first()).toBeVisible();

  // A tag page lists commands for that tag only.
  await page.goto('/tags/logs/');
  await expect(page.locator('[data-learn-results]')).toHaveCount(0);
  expect(errors).toEqual([]);
});

// Every command page is compared with the CLI by default (pushes to main).
// Pull requests set PARITY_SCOPE=sample: only the sample below, which covers
// each kind of page (several implementations, one, none beyond Portable,
// with and without use cases), plus the commands whose Markdown the pull
// request changed (PARITY_CHANGED, comma-separated ids).
const paritySample = [
  'grep',
  'echo',
  'awk',
  'ps',
  'curl',
  'git',
  'cd',
  'coreutils',
  'top',
  'locate',
];
const parityScope = process.env.PARITY_SCOPE === 'sample' ? 'sample' : 'all';
const parityChanged = (process.env.PARITY_CHANGED ?? '')
  .split(',')
  .filter(Boolean);
const catalogIds = new Set(catalog.entries.map((e: { id: string }) => e.id));
// A renamed or removed sample command must not silently shrink the sample.
for (const id of paritySample) {
  if (!catalogIds.has(id))
    throw new Error(`parity sample command missing: ${id}`);
}
const parityIds = new Set([...paritySample, ...parityChanged]);

for (const entry of catalog.entries) {
  if (parityScope === 'sample' && !parityIds.has(entry.id)) continue;
  for (const implementation of ['common', ...entry.implementations]) {
    test(`CLI/web parity: ${entry.id}/${implementation}`, async ({ page }) => {
      const response = JSON.parse(
        execFileSync(
          binary,
          [entry.id, '--implementation', implementation, '--format', 'json'],
          { encoding: 'utf8' },
        ),
      );
      const path = `/commands/${entry.id}/${implementation === 'common' ? '' : implementation + '/'}`;
      await page.goto(path);
      await expect(page.locator('.terminal-note code')).toHaveText(
        `explain ${entry.id} --implementation ${implementation} --details`,
      );
      // Use cases list commands like example sections do.
      const exampleSections = response.sections.filter(
        (s: { example_text?: string; question?: string }) =>
          s.example_text !== undefined || s.question !== undefined,
      );
      const optionSections = response.sections.filter(
        (s: { option_text?: string }) => s.option_text !== undefined,
      );
      const optionText =
        optionSections
          .map((s: { option_text: string }) => s.option_text.replace(/\n$/, ''))
          .join('\n\n') + '\n';
      const displaySections = response.sections.filter(
        (s: { id: string; example_text?: string; option_text?: string }) =>
          s.option_text === undefined || s.id === optionSections[0]?.id,
      );
      await expect(page.locator('[data-section-id]')).toHaveCount(
        displaySections.length,
      );
      expect(
        await page
          .locator('[data-section-id]')
          .evaluateAll((nodes) =>
            nodes.map((n) => n.getAttribute('data-section-id')),
          ),
      ).toEqual(displaySections.map((s: { id: string }) => s.id));
      await expect(page.locator('.prose pre')).toHaveCount(
        exampleSections.reduce(
          (count: number, s: { code: string[] }) => count + s.code.length,
          0,
        ) + (optionSections.length ? 1 : 0),
      );
      expect(
        await page.locator('.prose pre code.language-sh').allTextContents(),
      ).toEqual(exampleSections.flatMap((s: { code: string[] }) => s.code));
      if (optionSections.length) {
        expect(
          await page
            .locator('pre[data-copy-label="Copy options"] code')
            .textContent(),
        ).toBe(optionText);
        for (const line of optionText.split('\n'))
          expect(line.length).toBeLessThanOrEqual(100);
        const cliDetails = execFileSync(
          binary,
          [
            entry.id,
            '--implementation',
            implementation,
            '--details',
            '--width=0',
          ],
          { encoding: 'utf8' },
        );
        // The terminal aligns spellings and descriptions in two columns and
        // wraps them, so compare the words, not the line breaks.
        const words = (text: string) => text.split(/\s+/).join(' ');
        expect(words(cliDetails)).toContain(
          words(
            optionSections
              .map((s: { option_text: string }) => s.option_text)
              .join('\n'),
          ),
        );
      }
      const cliExamples = execFileSync(
        binary,
        [entry.id, '--implementation', implementation, '--width=0'],
        { encoding: 'utf8' },
      );
      // The terminal lays examples out differently from the page (a short
      // command gets an aligned trailing comment), but every command must
      // appear exactly as the page's copy buttons give it.
      for (const section of exampleSections) {
        for (const code of section.code) {
          for (const line of code.split('\n')) {
            expect(
              cliExamples
                .split('\n')
                .some(
                  (l: string) =>
                    l === line ||
                    (l.startsWith(line + '  ') &&
                      l.slice(line.length).trimStart().startsWith('# ')),
                ),
              `command line missing from CLI output: ${line}`,
            ).toBe(true);
          }
        }
      }
      for (const section of response.sections) {
        await expect(page.locator(`[id="${section.id}"]`)).toHaveCount(1);
      }
      for (const section of displaySections) {
        const node = page.locator(`[data-section-id="${section.id}"]`);
        await expect(node.locator('h2')).toHaveText(
          section.option_text !== undefined
            ? 'Options'
            : (section.question ?? section.title),
        );
        if (section.option_text !== undefined) continue;
        expect(await node.locator('pre code').allTextContents()).toEqual(
          section.code,
        );
        expect(normalizeHTML(await renderedHTML(node))).toBe(
          normalizeHTML(section.html),
        );
      }
      expect(response.content_revision).toBe(catalog.revision);
      await expect(page.locator('link[rel=canonical]')).toHaveAttribute(
        'href',
        `https://shell-explain.ninegene.com${path}`,
      );
      await expect(
        page
          .getByRole('navigation', { name: 'Implementation', exact: true })
          .locator('[aria-current=page]'),
      ).toHaveText(
        new RegExp(
          implementation === 'common'
            ? 'Portable'
            : implementation === 'apple'
              ? 'Apple'
              : implementation,
          'i',
        ),
      );
    });
  }
}

// Go escapes a double quote as &quot;; innerHTML serializes it raw. Same HTML.
const normalizeHTML = (s: string) =>
  s
    .replace(/&quot;/g, '"')
    .replace(/\s+/g, ' ')
    .trim();

// The rendered prose of a section, without what the page script adds.
async function renderedHTML(node: Locator) {
  return node.locator('.prose').evaluate((el) => {
    const copy = el.cloneNode(true) as HTMLElement;
    copy
      .querySelectorAll('button.term-help')
      .forEach((b) => b.replaceWith(b.textContent ?? ''));
    copy.querySelectorAll('button.copy-button').forEach((b) => b.remove());
    copy
      .querySelectorAll('pre, table')
      .forEach((e) =>
        ['tabindex', 'role', 'aria-label'].forEach((a) => e.removeAttribute(a)),
      );
    return copy.innerHTML;
  });
}

for (const guide of catalog.guides) {
  test(`CLI/web parity: guide ${guide.id}`, async ({ page }) => {
    const cli = JSON.parse(
      execFileSync(binary, ['learn', guide.id, '--format', 'json'], {
        encoding: 'utf8',
      }),
    );
    expect(cli.content_revision).toBe(catalog.revision);
    await page.goto(`/learn/${guide.id}/`);
    await expect(page.locator('.terminal-note code')).toHaveText(
      `explain learn ${guide.id}`,
    );
    await expect(page.locator('h1')).toHaveText(cli.guide.title);
    expect(
      await page
        .locator('[data-section-id]')
        .evaluateAll((nodes) =>
          nodes.map((n) => n.getAttribute('data-section-id')),
        ),
    ).toEqual(cli.guide.sections.map((s: { id: string }) => s.id));
    for (const section of cli.guide.sections) {
      const node = page.locator(`[data-section-id="${section.id}"]`);
      await expect(node.locator('h2')).toHaveText(section.title);
      expect(await node.locator('pre code').allTextContents()).toEqual(
        section.code,
      );
      if (section.title === 'Check yourself') {
        // The web shows the quiz form: the same questions and options as the
        // JSON, with the plain-text version kept for readers without scripts.
        expect(
          await node.locator('[data-question] legend').allTextContents(),
        ).toEqual(
          cli.guide.quiz.map(
            (q: { prompt: string }, i: number) => `${i + 1}. ${q.prompt}`,
          ),
        );
        for (const [i, q] of cli.guide.quiz.entries()) {
          expect(
            (
              await node
                .locator('[data-question]')
                .nth(i)
                .locator('label')
                .allTextContents()
            ).sort(),
          ).toEqual(q.options.map((o: { text: string }) => o.text).sort());
        }
        continue;
      }
      expect(normalizeHTML(await renderedHTML(node))).toBe(
        normalizeHTML(section.html),
      );
    }
    // Every diagram is described in words and is not something to copy.
    const diagrams = page.locator('pre:has(code.language-diagram)');
    for (const pre of await diagrams.all()) {
      await expect(pre.locator('button')).toHaveCount(0);
      await expect(pre).toHaveAttribute('role', 'img');
      expect(await pre.getAttribute('aria-label')).toMatch(/^Diagram: /);
    }
    // Every block that is not a diagram keeps its own copy button.
    await expect(page.locator('.prose pre button.copy-button')).toHaveCount(
      await page.locator('.prose pre:not(:has(code.language-diagram))').count(),
    );
  });
}

test('CLI/web parity: glossary terms and anchors', async ({ page }) => {
  const cli = JSON.parse(
    execFileSync(binary, ['glossary', '--format', 'json'], {
      encoding: 'utf8',
    }),
  ).glossary;
  await page.goto('/learn/glossary/');
  await expect(page.locator('h1')).toHaveText(cli.title);
  expect(
    await page
      .locator('[data-term-id]')
      .evaluateAll((nodes) => nodes.map((n) => n.getAttribute('data-term-id'))),
  ).toEqual(cli.terms.map((t: { id: string }) => t.id));
  for (const term of cli.terms) {
    const node = page.locator(`[id="${term.id}"]`);
    await expect(node).toHaveCount(1);
    await expect(node.locator('h2')).toHaveText(term.term);
    expect(normalizeHTML(await renderedHTML(node))).toBe(
      normalizeHTML(term.html),
    );
    for (const id of term.guides)
      await expect(
        node.locator(`.term-more a[href="/learn/${id}/"]`),
      ).toHaveCount(1);
  }
  await page.goto('/learn/glossary/#operating-system');
  await expect(page.locator('#operating-system')).toBeInViewport();
});

test('learn index, home page start section, navigation and learn-more links', async ({
  page,
}) => {
  const active = catalog.series.filter((s: { id: string }) =>
    catalog.guides.some((g: { series: string }) => g.series === s.id),
  );
  await page.goto('/learn/');
  await expect(page.locator('.series-section h2').first()).toHaveText(
    active[0].title,
  );
  await expect(page.locator('.guide-card')).toHaveCount(catalog.guides.length);
  for (const [i, guide] of catalog.guides.entries()) {
    const card = page.locator('.guide-card').nth(i);
    await expect(card.locator('a')).toHaveAttribute(
      'href',
      `/learn/${guide.id}/`,
    );
    await expect(card.locator('.guide-number')).toHaveText(String(i + 1));
  }
  await expect(
    page.getByRole('link', { name: 'Words You Will See' }),
  ).toHaveAttribute('href', '/learn/glossary/');
  await page.goto('/');
  await expect(
    page
      .getByRole('navigation', { name: 'Main navigation' })
      .getByRole('link', { name: 'Learn' }),
  ).toHaveAttribute('href', '/learn/');
  await expect(page.locator('.series-tiles .series-card')).toHaveCount(
    active.length,
  );
  const first = catalog.guides.find(
    (g: { series: string }) => g.series === active[0].id,
  );
  await expect(
    page.locator('.series-tiles .series-card a').first(),
  ).toHaveAttribute('href', `/learn/${first.id}/`);
  await page.getByRole('link', { name: 'All lessons', exact: true }).click();
  await expect(page).toHaveURL(/\/learn\/$/);
  // A command page lists the guides it names, and only those.
  await page.goto('/commands/ls/');
  const related = page.getByRole('navigation', { name: 'Related guides' });
  await expect(related.getByRole('link')).toHaveText(
    catalog.guides.find((g: { id: string }) => g.id === 'big-picture').title,
  );
  await expect(related.getByRole('link')).toHaveAttribute(
    'href',
    '/learn/big-picture/',
  );
  await page.goto('/commands/grep/');
  await expect(
    page.getByRole('navigation', { name: 'Related guides' }),
  ).toHaveCount(0);
});

test('guide pages: series navigation, related links, tables and mobile layout', async ({
  page,
}) => {
  const guide = catalog.guides.find(
    (g: { id: string }) => g.id === 'big-picture',
  );
  await page.goto(`/learn/${guide.id}/`);
  await expect(
    page
      .getByRole('navigation', { name: 'Guides in this series' })
      .getByRole('link', { name: guide.title }),
  ).toHaveAttribute('aria-current', 'page');
  const index = catalog.guides.indexOf(guide);
  await expect(page.locator('.guide-nav-next')).toHaveCount(
    index < catalog.guides.length - 1 ? 1 : 0,
  );
  await expect(page.locator('.guide-nav-prev')).toHaveCount(index > 0 ? 1 : 0);
  for (const name of guide.related_commands)
    await expect(
      page.locator(`#related a[href="/commands/${name}/"]`),
    ).toHaveCount(1);
  await expect(page.locator('.prose table')).toHaveCount(1);
  await expect(page.locator('.prose th').first()).toHaveText('Layer');
  // On a phone the page does not scroll sideways; wide blocks scroll inside.
  await page.setViewportSize({ width: 375, height: 800 });
  await page.goto(`/learn/${guide.id}/`);
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  const diagram = page.locator('pre:has(code.language-diagram)');
  expect(await diagram.evaluate((el) => el.scrollWidth > el.clientWidth)).toBe(
    true,
  );
  await expect(diagram).toHaveAttribute('tabindex', '0');
});

test('every command page shows its last updated date', async ({ page }) => {
  for (const entry of catalog.entries) {
    await page.goto(`/commands/${entry.id}/`);
    const updated = page.locator('.page-intro time');
    await expect(updated).toHaveText(entry.updated);
    await expect(updated).toHaveAttribute('datetime', entry.updated);
  }
});

test('copy preserves exact code and implementation links are shareable', async ({
  page,
  context,
}) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write']);
  await page.goto('/commands/sed/');
  await page.getByRole('link', { name: 'macOS / Apple' }).click();
  await expect(page).toHaveURL('/commands/sed/apple/');
  const buttons = page.getByRole('button', {
    name: 'Copy code example',
    exact: true,
  });
  const snippets = page.locator('pre code.language-sh');
  await expect(buttons).toHaveCount(codeBlockCount('sed', 'apple'));
  for (let index = 0; index < (await buttons.count()); index++) {
    const expected = await snippets.nth(index).textContent();
    await buttons.nth(index).click();
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
      expected,
    );
  }
  await expect(page.locator('.copy-status')).toContainText('Example copied');
  const options = await page
    .locator('pre[data-copy-label="Copy options"] code')
    .textContent();
  await page.getByRole('button', { name: 'Copy options', exact: true }).click();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
    options,
  );
  await expect(page.locator('.copy-status')).toHaveText('Options copied.');
});

test('desktop and mobile accessibility, keyboard navigation, and overflow', async ({
  page,
}) => {
  // The axe scan of 16 pages normally takes about 30 s, the default limit, so it
  // timed out on slower CI runners.
  test.setTimeout(120_000);
  for (const size of [
    { width: 1440, height: 1000 },
    { width: 390, height: 844 },
  ]) {
    await page.setViewportSize(size);
    for (const path of [
      '/',
      '/commands/grep/gnu/',
      '/commands/ls/',
      '/tags/text/',
      '/about/',
      '/cli/',
      '/learn/',
      '/learn/big-picture/',
      '/learn/glossary/',
    ]) {
      await page.goto(path);
      const results = await new AxeBuilder({ page })
        .withTags(['wcag2a', 'wcag2aa', 'wcag21aa'])
        .analyze();
      expect(results.violations).toEqual([]);
      expect(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
      ).toBe(true);
    }
  }
  // The page with guide and word results showing is scanned too.
  for (const size of [
    { width: 1440, height: 1000 },
    { width: 390, height: 844 },
  ]) {
    await page.setViewportSize(size);
    await page.goto('/commands/?q=stderr');
    await expect(page.locator('[data-learn]:visible').first()).toBeVisible();
    const results = await new AxeBuilder({ page })
      .withTags(['wcag2a', 'wcag2aa', 'wcag21aa'])
      .analyze();
    expect(results.violations).toEqual([]);
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
  }
  await page.goto('/commands/');
  await page.keyboard.press('Tab');
  await expect(
    page.getByRole('link', { name: 'Skip to content' }),
  ).toBeFocused();
  await page.keyboard.press('Enter');
  await page.getByLabel('Find a command or a use case').focus();
  await page.keyboard.type('ggrep');
  await expect(page.locator('[data-entry]:visible')).toHaveCount(1);
});

test('static pages work without JavaScript and use no third-party resources', async ({
  browser,
  baseURL,
}) => {
  const context = await browser.newContext({
    javaScriptEnabled: false,
    baseURL,
  });
  const page = await context.newPage();
  const external: string[] = [];
  page.on('request', (r) => {
    if (new URL(r.url()).origin !== new URL(baseURL!).origin)
      external.push(r.url());
  });
  await page.goto('/');
  await expect(page.getByRole('searchbox')).toBeDisabled();
  await expect(page.getByText('Search needs JavaScript.')).toBeVisible();
  await expect(
    page.getByRole('link', { name: 'Browse the command reference' }),
  ).toHaveAttribute('href', '/commands/');
  await page.goto('/commands/find/gnu/');
  await expect(
    page.getByRole('heading', { name: 'Examples', exact: true }),
  ).toBeVisible();
  // Example blocks, plus the one grouped Options block.
  await expect(page.locator('pre code')).toHaveCount(
    codeBlockCount('find', 'gnu') + 1,
  );
  expect(
    (await page.locator('pre code.language-sh').allTextContents()).join('\n'),
  ).toContain('find . -maxdepth');
  await expect(
    page.getByRole('heading', { name: 'Options', exact: true }),
  ).toBeVisible();
  expect(external).toEqual([]);
  await page.goto('/learn/big-picture/');
  await expect(
    page.getByRole('heading', { name: 'Goal', exact: true }),
  ).toBeVisible();
  expect(
    await page.locator('pre code.language-diagram').textContent(),
  ).toContain('KEYBOARD and SCREEN');
  await expect(page.locator('.prose table')).toHaveCount(1);
  expect(external).toEqual([]);
  await context.close();
});

test('home page offers search and lessons', async ({ page }) => {
  await page.goto('/');
  await expect(page.locator('h1')).toContainText('Learn the shell');
  await expect(page.locator('.hero-terminal')).toHaveCount(0);
  await expect(page.locator('#command-search, .command-list')).toHaveCount(0);
  await page.getByRole('searchbox').fill('grep');
  await page.getByRole('button', { name: /search/i }).click();
  await expect(page).toHaveURL(/\/commands\/\?q=grep/);
  await page.goto('/');
  const headings = await page.locator('main h2').allTextContents();
  expect(headings.indexOf('Saved in this browser.')).toBeGreaterThan(
    headings.indexOf('Start with a question'),
  );
  await expect(page.locator('[data-completed-count]').first()).toHaveText('0');
  await expect(
    page
      .getByRole('navigation', { name: 'Main navigation' })
      .getByRole('link', {
        name: 'Explain CLI',
      }),
  ).toHaveAttribute('href', '/cli/');
  await expect(page.locator('a[href="/install/"]')).toHaveCount(0);
});

test('Explain CLI page: terminal example and install steps', async ({
  page,
}) => {
  await page.goto('/cli/');
  await expect(page.locator('h1')).toContainText('explain');
  await expect(page.locator('.hero-terminal')).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Homebrew' })).toBeVisible();
  const response = await page.goto('/install/');
  expect(response?.status()).toBe(404);
});

test('Explain CLI page: captured output matches the built binary', () => {
  // Fails when the CLI's output or key help changes without the page being
  // regenerated (`just build && just cli-demos`).
  execFileSync(
    'python3',
    [
      fileURLToPath(
        new URL('../scripts/capture-cli-demos.py', import.meta.url),
      ),
      '--check',
    ],
    { encoding: 'utf8', stdio: 'pipe' },
  );
});

test('Explain CLI page: showcase sections, copy buttons and overflow', async ({
  page,
  context,
}) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write']);
  const demos = JSON.parse(
    readFileSync(
      new URL('../src/data/cli-demos.json', import.meta.url),
      'utf8',
    ),
  );
  await page.goto('/cli/');
  const main = page.locator('main');
  for (const heading of [
    'Why use it',
    'How to search and browse',
    'Help and usage',
    'Real output',
    'Install',
  ]) {
    await expect(
      main.getByRole('heading', { name: heading, exact: true }),
    ).toBeVisible();
  }
  // Call to action near the top and after the demos, both to the install section.
  await expect(page.locator('.hero a.button[href="#install"]')).toBeVisible();
  await expect(page.locator('.cta-band a[href="#install"]')).toBeVisible();
  await expect(page.locator('#install')).toHaveCount(1);
  // The key help lines shown are the ones the program prints.
  for (const line of [
    demos.tui.help_line,
    demos.tui.reference_help_line,
    demos.tui.typing_help_line,
  ]) {
    await expect(
      page.locator('pre[data-output]').filter({ hasText: line }).first(),
    ).toBeVisible();
  }
  // Every command block has its own copy button copying only that block;
  // captured output blocks have none.
  const commands = page.locator('.prose pre:not([data-output])');
  const count = await commands.count();
  expect(count).toBeGreaterThan(15);
  await expect(
    page.getByRole('button', { name: 'Copy code example' }),
  ).toHaveCount(count);
  await expect(page.locator('pre[data-output] button')).toHaveCount(0);
  for (const index of [0, 3, count - 1]) {
    const expected = await commands.nth(index).locator('code').textContent();
    await commands.nth(index).getByRole('button').click();
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
      expected,
    );
    expect(expected).not.toMatch(/^\s*\$/);
  }
  // A shown command is an `explain` command line and its output is shown.
  for (const demo of demos.demos) {
    await expect(
      page
        .locator('pre:not([data-output]) code', { hasText: demo.command })
        .first(),
    ).toBeVisible();
  }
  for (const width of [375, 320]) {
    await page.setViewportSize({ width, height: 800 });
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
  }
});

test('quiz: wrong answers retry, passing and confirming complete the lesson and update home', async ({
  page,
}) => {
  const guide = catalog.guides.find(
    (g: { id: string }) => g.id === 'big-picture',
  );
  await page.goto(`/learn/${guide.id}/`);
  const status = page.locator('.status-chip');
  await expect(status).toHaveText('Not started');
  const pick = async (right: boolean) => {
    for (const [i, q] of guide.quiz.entries()) {
      const answer = right
        ? q.options.find((o: { correct: boolean }) => o.correct)
        : q.options.find((o: { correct: boolean }) => !o.correct);
      await page
        .locator('[data-question]')
        .nth(i)
        .locator('label', { hasText: answer.text })
        .first()
        .locator('input')
        .check();
    }
    await page.getByRole('button', { name: 'Check answers' }).click();
  };
  // Radios and the confirm box keep their natural size (a global input rule
  // once stretched them across the page).
  for (const sel of ['[data-question] input', '[data-confirm]']) {
    const box = await page.locator(sel).first().boundingBox();
    expect(box!.width).toBeLessThan(30);
    expect(box!.height).toBeLessThan(30);
  }
  // An unanswered quiz says so on the page, with no native validation bubble.
  await page.getByRole('button', { name: 'Check answers' }).click();
  await expect(page.locator('[data-quiz-feedback]')).toContainText(
    'Answer every question first',
  );
  await expect(page.locator('[data-question].is-open')).toHaveCount(
    guide.quiz.length,
  );
  await expect(status).toHaveText('Not started');
  await pick(false);
  await expect(page.locator('[data-quiz-feedback]')).toContainText('0 of');
  await expect(status).toHaveText('Not started');
  await pick(true);
  await expect(page.locator('[data-quiz-feedback]')).toContainText(
    'Quiz passed',
  );
  await expect(status).toHaveText('In progress');
  await page.getByLabel('I have read this guide').check();
  await expect(status).toHaveText('Complete ✓');
  await page.reload();
  await expect(page.locator('.status-chip')).toHaveText('Complete ✓');
  await page.goto('/');
  await expect(page.locator('[data-completed-count]').first()).toHaveText('1');
  await page.goto('/learn/');
  await expect(page.locator(`[data-guide-status="${guide.id}"]`)).toHaveText(
    'Complete ✓',
  );
});

test('damaged saved progress is ignored with a warning', async ({ page }) => {
  await page.addInitScript(() =>
    localStorage.setItem('shell-explain.progress.v1', '{"nope":1}'),
  );
  await page.goto('/');
  await expect(page.locator('[data-completed-count]').first()).toHaveText('0');
  await expect(page.locator('[data-storage-warning]')).toBeVisible();
});

test('404 and visual review artifacts', async ({ page }) => {
  await page.goto('/404.html');
  await expect(
    page.getByRole('heading', { name: 'Take another path.' }),
  ).toBeVisible();
  await page.setViewportSize({ width: 1440, height: 1000 });
  await page.goto('/');
  await page.screenshot({
    path: '/tmp/shell-explain-desktop.png',
    fullPage: true,
  });
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/commands/sed/apple/');
  await page.screenshot({
    path: '/tmp/shell-explain-mobile.png',
    fullPage: true,
  });
});

test('selected sidebar items have one indicator', async ({ page }) => {
  for (const url of ['/commands/find/apple/', '/learn/big-picture/']) {
    await page.goto(url);
    const selected = page.locator('.variant-nav a[aria-current="page"]');
    await expect(selected).toHaveCount(1);
    await expect(selected.locator('span')).toHaveCount(0);
    await expect(selected).not.toContainText('●');
    expect(
      await selected.evaluate(
        (element) => getComputedStyle(element, '::after').content,
      ),
    ).not.toBe('none');
  }
});

test('lesson term help covers every guide and preserves no-script text', async ({
  page,
  browser,
  baseURL,
}) => {
  for (const guide of catalog.guides) {
    await page.goto(`/learn/${guide.id}/`);
    await expect(
      page.locator('button.term-help').first(),
      guide.id,
    ).toBeVisible();
    const ids = await page
      .locator('button.term-help')
      .evaluateAll((buttons) =>
        buttons.map((button) => (button as HTMLElement).dataset.term),
      );
    expect(new Set(ids).size, guide.id).toBe(ids.length);
    for (const id of guideTerms[guide.id]) {
      expect(ids, `${guide.id}: ${id} is not marked`).toContain(id);
      expect(
        termReferences[id]?.length,
        `${id} needs a reference`,
      ).toBeGreaterThan(0);
      expect(
        termReferences[id].every((ref) => new URL(ref).protocol === 'https:'),
      ).toBe(true);
      expect(
        catalog.glossary.terms.some((term: { id: string }) => term.id === id),
        `${guide.id}: ${id}`,
      ).toBe(true);
    }
    await expect(page.locator('[data-term-hint]')).toBeVisible();
    await expect(
      page.locator(
        'pre button.term-help, a button.term-help, .quiz button.term-help',
      ),
    ).toHaveCount(0);
  }
  await page.goto('/learn/fetch-from-the-web/');
  const term = page.getByRole('button', { name: 'HTTP', exact: true });
  await term.focus();
  await page.keyboard.press('Enter');
  const dialog = page.getByRole('dialog');
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole('heading', { name: 'HTTP' })).toBeVisible();
  expect(
    (await new AxeBuilder({ page }).include('.term-dialog').analyze())
      .violations,
  ).toEqual([]);
  await expect(dialog.locator('a[target="_blank"]').first()).toHaveAttribute(
    'href',
    'https://developer.mozilla.org/en-US/docs/Glossary/HTTP',
  );
  await page.keyboard.press('Escape');
  await expect(dialog).toBeHidden();
  await expect(term).toBeFocused();
  await term.click();
  await dialog.getByRole('button', { name: 'Back to the lesson' }).click();
  await expect(term).toBeFocused();
  await page.setViewportSize({ width: 375, height: 700 });
  await term.click();
  const dialogBox = await dialog.boundingBox();
  expect(dialogBox).not.toBeNull();
  expect(dialogBox!.x + dialogBox!.width).toBeLessThanOrEqual(375);
  await dialog.getByRole('button', { name: 'Close explanation' }).click();
  await expect(term).toBeFocused();
  const context = await browser.newContext({
    javaScriptEnabled: false,
    baseURL,
  });
  const plain = await context.newPage();
  await plain.goto('/learn/fetch-from-the-web/');
  await expect(plain.locator('button.term-help')).toHaveCount(0);
  await expect(plain.locator('[data-term-hint]')).toBeHidden();
  await expect(plain.locator('.guide-body')).toContainText('HTTP');
  await context.close();
});
