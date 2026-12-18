# Interface writing and right-to-left localization

Primary interface-copy principles from official Apple WWDC UX writing sessions and Apple's Right to Left Human Interface Guidelines, together with Hebrew/RTL interface mechanics. Sources read 2026-11-19 and 2026-11-22.

## Interface writing — Apple WWDC25 404

- **Source:** Liv Huntley and Jennifer Bush, "Make a big impact with small writing changes", WWDC25 (June 2025, 16:01), https://developer.apple.com/videos/play/wwdc2025/404/.
- **Summary quote:** "UX writing is all about economy of language."
- **Four documented edits:**
  1. *Remove fillers:* Cut empty-space padding, qualifying adverbs that assume the user's state ("simply", "quickly"), unserious error interjections ("uh oh", "oops"), insincere alert apologies/politeness ("sorry", "please", "thank you" when adding no meaning), and exclamation marks or minimizing words on bad news. Keep descriptive adverbs that explain mechanism ("automatically").
  2. *Avoid repetition:* Merge redundant headline and body lines into one concrete fact with its number (for example, "Delivery delayed 10 minutes"). The headline gives the instruction; the body adds new information such as why it matters.
  3. *Lead with the why:* Structure errors, tips, and sensitive inputs as "To get X, do Y" (for example, "To get reservation updates, enter your phone number").
  4. *Maintain a word list:* Record the preferred term, banned synonyms, definition, verbs, and button labels so the same action carries one consistent name on every screen. Read interface text aloud to catch fillers and repetition.

## Interface writing — Apple WWDC22 10037

- **Source:** Kaely Coon and Jennifer Bush, "Writing for interfaces", WWDC22 (June 2022, 23:30), https://developer.apple.com/videos/play/wwdc2022/10037/.
- **Framework:** **PACE** — Purpose, Anticipation, Context, Empathy.
- **Quote:** "be specific about the action the buttons are going to take."
- **Concrete screen patterns:**
  - *Standalone headers and buttons:* Users scan headings and button labels first; both must explain the action without requiring body copy.
  - *Destructive alerts:* Ask a specific question in the title naming the object and answer with the concrete verb (`Remove iPhone?` → `Remove` / `Cancel`). Never use `Yes` and `No`, and avoid pairing a `Cancel` dismiss button beside a cancellation action.
  - *Error anatomy:* Omit internal error codes and "oops"; state what failed, offer the fix as the primary button, and give a way to continue as the secondary button.
  - *Non-instant waits:* State expected duration and what happens next (for example, "may take a few minutes", followed by a notification) rather than showing an unlabeled spinner.
  - *Empty states:* Explain how content will appear here; avoid idioms and untranslatable humor.
  - *Placement:* Place instructions and errors directly next to the control or field where the user's eyes already are.
  - *Gender neutrality:* Avoid unnecessary gender references ("person" rather than "man" or "woman").

## Right-to-left (RTL) layout and typography

- **Source:** Apple Human Interface Guidelines, "Right to left", https://developer.apple.com/design/human-interface-guidelines/right-to-left (read 2026-11-19 and 2026-11-22).
- **Mirroring rules:**
  - Flip directional navigation controls (back, forward, next, progress indicators).
  - Never reverse digits or phone numbers (digits remain left-to-right islands inside RTL layouts).
  - "Don't flip logos or universal signs and marks." "Avoid flipping images like photographs, illustrations, and general artwork."
  - "Reverse the positions of images when their order is meaningful." (Grids and sequences fill from right to left.)
- **Typography and alignment:**
  - "it often works well to increase the RTL font size by about 2 points" when RTL scripts sit beside Latin capitals.
  - "Use a consistent alignment for all text items in a list" (including Latin-script titles inside an RTL list).
  - Isolate mixed-direction brand names, phone numbers, and Latin snippets inside RTL sentences using HTML `<bdi>` elements so punctuation and surrounding words do not reorder.
  - Use CSS logical properties (`inline-start`, `inline-end`, `margin-inline`, `padding-inline`, `inset-inline`) instead of physical `left`/`right`.

## Hebrew interface copy mechanics

Observations compiled from Hebrew UX writing practice and web internationalization standards (read 2026-11-19 and 2026-11-22):

- **Gender neutrality:** Hebrew verbs and adjectives inflect for gender in the second-person singular. Neutral UI patterns avoid slash forms (which fail screen readers and reading aloud) by using:
  - Action nouns for button labels (for example, saving/adding forms rather than gendered imperatives).
  - Infinitive clauses for "lead with the why" prompts and confirmation questions (infinitives carry no gender).
  - Second-person plural imperatives or impersonal present-tense forms for instructions.
- **Pluralization:** Hebrew has singular, dual, and plural forms handled natively by `Intl.PluralRules('he')`.
- **Filler equivalents:** Common English filler adverbs ("simply", "easily", "quickly") have direct Hebrew equivalents that lengthen already-longer neutral phrasing without adding information.
- **Punctuation with Latin brands:** Prefixing Hebrew prepositions onto Latin brand names uses the Hebrew maqaf (`־`) and requires checking bidirectional rendering so the preposition stays attached to the leading edge of the Latin run.
