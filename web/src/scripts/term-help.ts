type Term = {
  id: string;
  term: string;
  html: string;
  references: string[];
};
const data = document.querySelector<HTMLScriptElement>('#term-help-data');
const hint = document.querySelector<HTMLElement>('[data-term-hint]');

if (data && hint && typeof HTMLDialogElement !== 'undefined') {
  const terms: Term[] = JSON.parse(data.textContent || '[]');
  const used = new Set<string>();
  const specialCase = new Set([
    'API',
    'ASCII',
    'BSD',
    'CPU',
    'GNU',
    'HTTP',
    'JSON',
    'PATH variable',
    'PID',
    'POSIX',
    'URL',
    'UTF-8',
  ]);
  const aliases: Record<string, string[]> = {
    redirection: ['redirect'],
    library: ['libraries'],
    'path-variable': ['PATH'],
    stdin: ['standard input'],
    stdout: ['standard output'],
    stderr: ['standard error'],
    'symbolic-link': ['symlink', 'link'],
    'executable-file': ['executable file'],
  };
  const patterns = terms.map((term) => {
    const spellings = [term.term, ...(aliases[term.id] ?? [])]
      .sort((a, b) => b.length - a.length)
      .map((word) => word.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
      .join('|');
    const suffix = specialCase.has(term.term) ? '' : '(?:es|s)?';
    return {
      term,
      regex: new RegExp(
        `(^|[^\\p{L}\\p{N}_])((?:${spellings})${suffix})(?![\\p{L}\\p{N}_])`,
        specialCase.has(term.term) ? 'u' : 'iu',
      ),
    };
  });

  const dialog = document.createElement('dialog');
  dialog.className = 'term-dialog';
  dialog.setAttribute('aria-labelledby', 'term-dialog-title');
  dialog.innerHTML =
    '<div class="term-dialog-head"><h2 id="term-dialog-title"></h2><button type="button" class="term-close" aria-label="Close explanation">×</button></div><div class="term-dialog-body"></div><div class="term-dialog-foot"><button type="button" class="button">Back to the lesson</button></div>';
  document.body.append(dialog);
  const title = dialog.querySelector<HTMLElement>('h2')!;
  const body = dialog.querySelector<HTMLElement>('.term-dialog-body')!;
  let opener: HTMLButtonElement | null = null;
  dialog
    .querySelectorAll<HTMLButtonElement>('button')
    .forEach((button) =>
      button.addEventListener('click', () => dialog.close()),
    );
  dialog.addEventListener('close', () => opener?.focus());
  dialog.addEventListener('click', (event) => {
    if (event.target === dialog) dialog.close();
  });

  const open = (term: Term, button: HTMLButtonElement) => {
    opener = button;
    title.textContent = term.term;
    // HTML is generated from the project's reviewed glossary Markdown.
    body.innerHTML = term.html;
    const glossaryLink = document.createElement('a');
    glossaryLink.href = `/learn/glossary/#${term.id}`;
    glossaryLink.textContent = 'View in the glossary';
    const paragraph = document.createElement('p');
    paragraph.append(glossaryLink);
    body.append(paragraph);
    if (term.references.length) {
      const label = document.createElement('p');
      label.textContent = 'More about this term (opens in a new tab):';
      body.append(label);
      const list = document.createElement('ul');
      for (const reference of term.references) {
        const item = document.createElement('li');
        const link = document.createElement('a');
        link.href = reference;
        link.target = '_blank';
        link.rel = 'noopener noreferrer';
        link.textContent = new URL(reference).hostname;
        item.append(link);
        list.append(item);
      }
      body.append(list);
    }
    dialog.showModal();
  };

  // Walk only authored prose, never code, existing links, headings or quizzes.
  for (const scope of document.querySelectorAll<HTMLElement>(
    '[data-term-scope]',
  )) {
    const walker = document.createTreeWalker(scope, NodeFilter.SHOW_TEXT, {
      acceptNode(node) {
        const parent = node.parentElement;
        return parent?.closest(
          'a, button, pre, code, h1, h2, h3, h4, h5, h6, script, style',
        )
          ? NodeFilter.FILTER_REJECT
          : NodeFilter.FILTER_ACCEPT;
      },
    });
    const nodes: Text[] = [];
    while (walker.nextNode()) nodes.push(walker.currentNode as Text);
    for (const node of nodes) {
      let remaining = node.data;
      const fragment = document.createDocumentFragment();
      while (remaining) {
        const matches = patterns
          .filter(({ term }) => !used.has(term.id))
          .flatMap(({ term, regex }) => {
            const match = regex.exec(remaining);
            return match
              ? [{ term, index: match.index + match[1].length, text: match[2] }]
              : [];
          })
          .sort((a, b) => a.index - b.index || b.text.length - a.text.length);
        const match = matches[0];
        if (!match) {
          fragment.append(remaining);
          break;
        }
        fragment.append(remaining.slice(0, match.index));
        const button = document.createElement('button');
        button.type = 'button';
        button.className = 'term-help';
        button.dataset.term = match.term.id;
        button.textContent = match.text;
        button.setAttribute('aria-haspopup', 'dialog');
        button.addEventListener('click', () => open(match.term, button));
        fragment.append(button);
        used.add(match.term.id);
        remaining = remaining.slice(match.index + match.text.length);
      }
      node.replaceWith(fragment);
    }
  }
  if (used.size) hint.hidden = false;
}
