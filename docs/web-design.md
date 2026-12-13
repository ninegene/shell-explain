# Website design guidelines

Use these guidelines for the Shell Explain website. It is a practical shell manual for technical readers and beginners, including older readers. Favor a clear, distinctive technical editorial layout over a generic marketing theme. Keep content easy to find, scan and read; do not sacrifice accuracy or accessibility for decoration.

## Color and surfaces

Use the Slate & Cobalt palette for new and revised interfaces:

| Role | Color | Use |
| --- | --- | --- |
| Canvas | `#F5F6F8` | Page background |
| Surface | `#FFFFFF` | Cards, inputs and callouts |
| Subtle surface | `#EAECEF` | Tags and quiet surfaces |
| Code surface | `#D9DFE6` | Inline code and code blocks |
| Primary ink | `#14171A` | Headings, main text and dark controls |
| Secondary ink | `#47505A` | Descriptions and supporting text |
| Muted ink | `#66707A` | Secondary captions and icons, where contrast permits |
| Accent | `#1D4ED8` | Links, controls, focus and active indicators |
| Accent hover | `#1E40AF` | Interactive hover states |
| Border | `#D5DCE2` | Rules and card outlines |

Use link-colored text only for interactive links and controls, not ordinary text, headings, decorative punctuation, prompts or eyebrows. Use primary or secondary ink for non-interactive text.

Reserve green (`#15803D`), amber (`#B45309`) and red (`#B91C1C`) for success, warnings and errors respectively. Check text and control contrast against their actual backgrounds; do not rely on color alone to convey status. Use restrained borders instead of decorative shadows or tilted panels. Use light slate code blocks with charcoal text and a subtle border; keep terminal illustrations consistent with the slate palette and ensure text has sufficient contrast.

## Type and readability

Use relative `rem` sizes so browser font preferences and zoom work. Do not set a fixed pixel size on the root. The targets below assume a 16px browser default; accommodate larger defaults and narrow screens without clipping or horizontal page overflow.

| Role | Size | Line height |
| --- | --- | --- |
| Page title | `2.25rem`–`2.5rem` | 1.15–1.2 |
| Section heading | `1.375rem`–`1.5rem` | 1.25–1.3 |
| Body, prose and card descriptions | `1.0625rem`–`1.125rem` | 1.6–1.7 |
| Code blocks | `1rem` | About 1.65 |
| Inputs, selects and buttons | `1rem`–`1.0625rem` | About 1.4 |
| Form labels and top navigation | `0.9375rem`–`1rem` | About 1.35 |
| Secondary metadata and tags | `0.8125rem`–`0.875rem` | At least 1.45 |
| Micro-labels | At least `0.75rem` | 1.3–1.4 |

Nothing essential to reading or clicking should fall below `0.75rem`; prefer at least `0.8125rem` for secondary text and larger interactive labels. Keep compact labels legible with spacing and contrast instead of tiny type. Use clear sans-serif headings and body text; use monospace for commands, code, tags and technical labels. Keep the home hero headline restrained, rather than oversized.

## Navigation and discovery

- Make search and the learning path easy to find on the home page. Help readers choose between lessons, command reference and the CLI.
- In catalog search, show matching **Guides and words** before commands. Show three matches initially, with a keyboard-accessible control to show all and collapse them again. Counts should describe all matches, not just those visible in the preview.
- Show each guide or word title and its type on the first line and its summary on the next. Boxed titles use bold accent-colored links without a persistent underline; provide a visible hover treatment and keyboard focus. Inline prose links should remain clearly identifiable, including an underline.
- Keep command cards scannable: command name, summary, tags, then implementation coverage. Provide sufficient spacing and line height for metadata.
- Provide clear implementation choices and page navigation. The selected implementation uses a dark background, white text and a distinct indicator. Use a white callout with a cobalt left border for implementation context.
- Preserve visible spaces between text and adjacent links, including after punctuation. In Astro, use explicit whitespace where needed.

## Controls and examples

Use labels above fields, visible focus indicators, and input and button heights around 44–48px or larger. Ensure dropdown arrows are large enough to see, inset from the edge and separated from the selected text. Primary buttons use a cobalt (`#1D4ED8`) background and white text, with a deep navy (`#1E40AF`) hover state. Keep button text white even inside prose. Support keyboard operation, responsive layouts and reduced motion.

Use light slate (`#D9DFE6`) code blocks with charcoal text, a subtle border and a contrasting copy button. Preserve horizontal scrolling for long commands. Examples and descriptions must agree and come from the shared reviewed content. Never alter copyable command text or combine separate examples for presentation. A terminal illustration should be readable and should not imply that the site runs commands. Preserve the project's existing content, implementation-selection and CLI/web parity rules in `AGENTS.md`.

For UI changes, run the relevant Astro checks and browser tests described in [development.md](development.md). Inspect desktop and mobile layouts, focus states, text wrapping, zoom and contrast when possible; report any checks that could not be run.
