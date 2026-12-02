# The brand in the product

The mark and the files made from it. They are drawn on the design canvas: the branding sheet (§03,
*Logotype construction*) and its *Brand kit* page. The files are in [`web/brand/`](../web/brand/).
This page says which file goes where, and the few rules that keep the mark readable.

Nothing here is new drawing. Every file is the sheet's mark or its tile, sized for one place.

## The two marks

- **The lockup.** The wordmark `archdoc` in JetBrains Mono 500, lowercase. Under it is a 1px rule
  the width of the letters. On it is a **head**: a tick that crosses the rule, at the sixth of eight
  positions (`left: (width − 1.5px) × 5 / 7`).
  - From 24px type up, the lockup has all eight ticks: 1.5 × 5px each, with the head 18px tall,
    11px above the rule and 6px below.
  - Below 24px, the plain ticks go and the head alone stays: 11px tall, 5px above the rule and 5px
    below. That is the **header lockup**.
- **The tile.** The lockup with the letters taken out, on a magenta square.
  - The 32 form keeps the first, middle and last tick, with the head in the middle.
  - The 16 form keeps the head and one plain tick after it, with the head lengthened so it
    survives at 16px.

## Where each goes

| Place | File or form | Notes |
|---|---|---|
| The browser tab: the app, the published site, the website | `favicon.svg` and `favicon-32.png` | The PNG is for Safari and anything without SVG. Named from `web/host/index.html` (and the platform's `index.html`) by relative path: Vite takes each into `assets/`, so a page finds them at any depth and under any subpath |
| Top-left of every bar: the app (`TopBar`), the website bar (`WebsiteBar`), the account pages | the **header lockup, in HTML and CSS** | Not an image, so it follows the theme. It goes home, as the wordmark does |
| Sign-in and other pages where the name stands alone | the lockup in HTML and CSS, 24px type and up, all eight ticks | `Lockup large` (`web/app/src/shell/BrandLockup.tsx`). The PDF's cover is signed with it, at its foot: the cover is about the reader's project |
| Phone home screen, bookmarks | `apple-touch-icon.png` (180, full square) | The phone rounds the corners itself |
| An installable app's manifest | `icon-192.png` and `icon-512.png` (rounded tile); `icon-square-512.png` as `maskable` | When the app becomes installable |
| The README's first line | `lockup-light.svg` and `lockup-dark.svg`, in a `<picture>` | The text is outlined, so no font is needed |
| Email | `email-header@2x.png`, shown at 113 × 53 | Email apps do not show SVG reliably |
| A link to the website | `og-image.png` (1200 × 630), as `og:image` | Not on a published site: its pages are about the reader's project |
| The repository's social preview | `social-preview.png` (1280 × 640) | Uploaded by hand: Settings → General |
| A GitHub App, an organisation or account picture | `icon-square-512.png` | Uploaded by hand. GitHub draws it in a circle or a rounded square, so the file is square |
| Places where CSS cannot reach (a slide, a document) | `lockup-header-light.svg` and `lockup-header-dark.svg` | The PDF's page edges: an edge takes text or an image, so the light file, copied verbatim into `web/app/src/ui/lockupFile.ts` (a test holds it to this file) |

**Never inside the reader's project:** not on a diagram, in a legend, or in an exported SVG. Those
drawings are theirs.

## Light and dark

**The tab follows the browser's theme, not archdoc's.** The tab bar is the browser's: a person can
choose archdoc's light theme in a dark browser. So `favicon.svg` carries both colourings and
switches them with `prefers-color-scheme`, inside the file:

| Browser | Tile | Mark | Contrast |
|---|---|---|---|
| Light | `#A31F62` | `#FBFCFC` | mark 7.0 : 1; tile 5.5 : 1 on Chrome's light bar |
| Dark | `#C4739B` (the dark theme's accent) | `#15201E` | mark 5.0 : 1; tile 3.6 : 1 on grey, 4.9 : 1 on black |

A graphite tile falls to 1.0–1.4 : 1 on a dark tab bar, so it disappears. That is why the tab
icon is never graphite.

**The bar follows archdoc's theme.** The header lockup is text and two lines drawn in CSS:

```html
<button class="brand-mark" aria-label="archdoc">
  <span class="brand-lockup" aria-hidden="true">
    <span class="brand-word">archdoc</span><span class="brand-rule"></span><span class="brand-head"></span>
  </span>
</button>
```

It is built once, as `BrandLockup` (`web/app/src/shell/BrandLockup.tsx`, its CSS in `styles/shell.css`),
which every bar uses: a button that goes home in the app and the website bar, a link on the account
pages. The name is on the button or link; the drawing inside is hidden from screen readers. Its focus
ring goes round the lockup.

- The letters and the rule take `--ink`; the rule is at 85% opacity.
- The head takes `--accent`.

`tokens.css` already redefines both for the dark theme, whether it comes from the system or from
the theme button, so the lockup changes with the page:

| Theme | Letters and rule | Head |
|---|---|---|
| Light | `#15201E` on paper, 16 : 1 | `#A31F62`, 7.0 : 1 |
| Dark | `#E3E6E5` on graphite, 13 : 1 | `#C4739B`, 5.0 : 1 |

The sheet's magenta would fall to 2.3 : 1 on graphite, which is why the dark head is lighter. On a
magenta ground the lockup is one ink only: the head takes the letters' colour.

## The files

| File | What it is |
|---|---|
| `favicon.svg` | The 16 form; light and dark inside |
| `favicon-32.png` | The 16 form, light, 32 × 32 |
| `icon.svg` | The 32 form, rounded tile |
| `icon-square.svg` | The 32 form, full square |
| `apple-touch-icon.png` | 180, full square |
| `icon-192.png`, `icon-512.png` | The rounded tile |
| `icon-square-512.png` | 512, full square |
| `lockup-light.svg`, `lockup-dark.svg` | All eight ticks, at 44px type |
| `lockup-header-light.svg`, `lockup-header-dark.svg` | The head alone, at 17px type |
| `social-preview.png`, `og-image.png` | The lockup on paper, with the README's first line |
| `email-header@2x.png` | The header lockup on white, 2× |

The SVGs are the sources. Their text is JetBrains Mono Medium, outlined into paths. The PNGs are
renders of the SVGs.

Change the mark on the canvas first, then make the files again from it. Never edit a PNG by hand.
