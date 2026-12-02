# Maintainer guide: updating the Aquamor website

This guide is for the person who maintains the site, not for the Aquamor team. The client does not edit files, run commands or deploy: they send change requests, and the maintainer makes the change, checks it and publishes it. The one-page guide for the client is [how-to-request-a-change.md](how-to-request-a-change.md).

You do not need a framework or a build step: the site is plain HTML, CSS and JavaScript, and the prices it shows are written directly in the files.

The day-to-day edits are in a few places:

| What you want to change | Where it lives |
|---|---|
| Text, headings, contact details, FAQ | `web/index.html` |
| Prices | `web/js/order.js`, `web/js/planner.js` and `web/price-card.html` (see the price table below) |
| Photos and captions | `web/assets/img/`, `web/css/photos.css` and the gallery in `web/index.html` |
| Swahili wording | `web/js/i18n.js` |

Everything is kept in the git repository. Make the change on a branch, open a pull request, wait for the checks, then merge. Keep a copy of the current site before a big edit.

---

## 1. Edit text

1. Open `web/index.html` in a text editor.
2. Use your editor's search (Ctrl+F or Cmd+F) to find the sentence you want to change.
3. Edit only the text between the tags, for example:

   ```html
   <h2>How it works</h2>
   <p class="lead">Three simple steps from your first message to water at your door.</p>
   ```

4. If the page has a Swahili version, add or update the matching entry in the `SW` dictionary in `web/js/i18n.js`. The dictionary is keyed by the **exact English text**, so if you change the English sentence, change the key too. Otherwise the Swahili version silently falls back to English.

   ```js
   "How it works": "Inafanyaje kazi",
   ```

5. Save the file and preview it (section 4).

**Tip:** contact details and opening hours appear in more than one place. If the phone, WhatsApp, email, hours or Paybill changes, search the whole `web/` folder for the old value and update every copy, including the structured data in the `<head>` of `index.html`.

Opening hours are also stored as minutes since midnight in the `H` table in `web/js/i18n.js`, which drives the live "Open now / Closed now" line. Update it too (the shop currently opens at 8:30am, which is `510`, and closes at 9:00pm, which is `1260`), then check the line on the page.

---

## 2. Edit prices

Prices are repeated in several files on purpose: the browser needs them, and the server checks orders against its own list. Change them together, otherwise the site and the API will disagree.

| Price | File | What to edit |
|---|---|---|
| Refills and new-bottle ranges in the order builder | `web/js/order.js` | `PRICE` (the lower bound for ranges) and the matching text in `items` (for example `Ksh 450–550 · bottle + water`) |
| Refills in the refill planner | `web/js/planner.js` | `SIZES` |
| Notes, FAQ and the order summary text | `web/index.html` | the order note and the FAQ answers |
| Printable shop card | `web/price-card.html` | the prices and ranges in the card |
| Swahili copies of the notes and FAQ | `web/js/i18n.js` | the `SW` entries that contain prices |
| Server-side prices | `backend/internal/catalog/catalog.go` | the catalog used by `POST /api/v1/orders` |

Only publish a price that the client has confirmed in writing. If a price is not confirmed, do not add it. Bottled water is deliberately quoted by quantity, as the client asked; the order builder labels those items "Price on quotation" and leaves them out of the estimated total. Refills are fixed (5L Ksh 50, 10L Ksh 100, 20L Ksh 200); new bottles are ranges (20L regular Ksh 450–550, 20L hard Ksh 1,000–1,700, 10L Ksh 200–250, 5L Ksh 100) and include the bottle and the water; the estimated total uses the lower bound.

After a price change, check it on the page in English and Swahili, in the order builder, in the planner and on the price card.

---

## 3. Add a gallery photo

You need two copies of the same photo: a JPG (fallback) and a WebP (smaller, used when the browser supports it).

1. **Prepare the files.** Resize the long edge to about 1000–1200px and save a JPG (`myphoto.jpg`) and a WebP (`myphoto.webp`) with the same name. Keep the file size small; the gallery loads many photos.
2. **Put both files in `web/assets/img/`.**
3. **Add a photo class** at the end of `web/css/photos.css`, replacing `myphoto` with your file name:

   ```css
   .p-myphoto{background-image:url("../assets/img/myphoto.jpg");background-image:-webkit-image-set(url("../assets/img/myphoto.webp") type("image/webp"),url("../assets/img/myphoto.jpg") type("image/jpeg"));background-image:image-set(url("../assets/img/myphoto.webp") type("image/webp"),url("../assets/img/myphoto.jpg") type("image/jpeg"))}
   ```

4. **Add a tile** inside the gallery reel (`<div class="reelgroup">`) in `web/index.html`, next to the other `<button class="g">` tiles. Add it only once: the script makes a second copy for the automatic loop:

   ```html
   <button class="g" data-c="bottles" data-k="myphoto" aria-label="A short description of the photo">
     <picture><source srcset="assets/img/myphoto.webp" type="image/webp"><img src="assets/img/myphoto.jpg" alt="" width="1000" height="750" loading="lazy" decoding="async"></picture>
     <span>A short description of the photo</span>
   </button>
   ```

   - `data-k` must match the class name without `.p-` (`myphoto`).
   - `data-c` is the filter category: `bottles`, `events`, `refills` or `team`. You can use more than one, separated by a space.
   - `aria-label` and the `<span>` should say what the photo shows; they are also used by the enlarged view.
   - Use the real width and height of the file in the `img` tag.

5. **Add the Swahili caption** to `web/js/i18n.js`, keyed by the exact English caption:

   ```js
   "A short description of the photo": "Maelezo mafupi ya picha",
   ```

6. **Update the photo count** in `docs/status.md` (the "Our work (gallery)" line) and in `web/README.md` if the number is written there.

7. Preview the gallery. The photos move slowly from right to left and pause when you hover, focus or press **Pause photos**. Test the filter buttons and tap the photo to check the enlarged view. In reduced-motion mode the reel does not move and can be scrolled sideways by hand.

Permission to show people in a photo must be confirmed by the client before it goes on the site.

### Banner (background) photos

The fading banners in the hero, the order, designer and contact sections rotate
through several photos. Only the first photo of each banner is downloaded with the
page; the rest keep their sources in `data-src` and `data-srcset` and
`web/js/gallery.js` loads each one just before it is shown. When you add a slide,
follow the same pattern: the first `<picture>` keeps `src`/`srcset` (and gets
`class="on"`), and every later `<picture>` uses `data-src` on the `<img>` and
`data-srcset` on both the `<source>` and the `<img>`. If you leave a later slide
with a plain `src`, it still works but downloads with the page again.

---

## 4. Preview the site locally

### Static site (fastest)

```sh
cd web
python3 -m http.server 8000
```

Open <http://localhost:8000>. Stop the server with Ctrl+C.

### Full site with the Go API

From the repository root:

```sh
ADMIN_TOKEN="choose-a-long-random-token" go run ./backend/cmd/server
```

Open <http://localhost:8080>. The API serves the same `web/` folder.

---

## 5. What to check before publishing

- [ ] Prices match in the order builder, the planner, the notes, the price card and `backend/internal/catalog/catalog.go`
- [ ] English and Swahili both read correctly (the SW button at the top)
- [ ] The page looks right on a phone (about 360–390px wide) and on a desktop
- [ ] Light and dark mode (change your phone or browser theme)
- [ ] The WhatsApp buttons open a chat with the right message
- [ ] New photos load, and the gallery filters and enlarged view work
- [ ] The pull-request checks are green. They run `go build ./...`, `go vet ./...` and `node --check` on every file in `web/js/`; if you check locally, run `node --check` one file at a time
- [ ] The title, description and canonical URL in the `<head>` are correct for the live domain
- [ ] Nothing private was added: no admin token, no customer names or phone numbers, no Paybill photo that the client has not approved

---

## 6. Publishing, domain, hosting and support

Publishing is the maintainer's job. The client never edits files or deploys. Merge the approved change to `main` and let the hosting pull or deploy the repository; ask whoever set up hosting for the exact deploy step if it is not automatic. Tell the client when the change is live.

Fill this in at handover and keep it with the client:

| Item | Detail | Owner |
|---|---|---|
| Domain name | `aquamorwater.co.ke` (preferred) | register under AQUAMOR PURIFIED DRINKING WATER |
| Registrar account | | to agree in writing |
| Hosting account | | to agree in writing |
| Who pays the yearly domain and hosting renewals | | to agree in writing |
| TLS / HTTPS | site must be served over HTTPS; the Go API must sit behind a TLS-terminating reverse proxy and port 8080 must not be public | |
| Backups | git repository (and a copy of the database if orders are used) | |
| Support contact | | to agree in writing |

**Security note:** the admin token for the orders list is a password. Never put it in `web/`, in a screenshot, or in a shared chat. The orders endpoint must only be used over HTTPS.

To see or export orders, open `https://<domain>/admin.html` and enter the admin token. The page is not linked from the public site, and the token stays in that browser tab until you close it or press Sign out. Use **Export CSV** to download the orders that match the current search and filters. The page shows customer names, phone numbers and email addresses, so do not open it on a shared or public computer.

The same page has a **Reviews** panel below the orders. New reviews arrive as **Pending** and are not visible on the public site. Read each one and press **Approve** to publish it under "Reviews from this website", or **Reject** to hide it. Approved reviews can be rejected later, and rejected reviews can be approved again. The panel shows the name, rating, comment and date exactly as submitted. It loads 100 reviews at a time; press **Load more reviews** at the bottom to see older ones.

**On the live GitHub Pages site**, reviews are stored in Supabase and appear immediately; the admin panel above only works on a self-hosted Go deployment. To remove spam or hide a review from the live site, open the Supabase dashboard → **Table Editor** → `reviews`, then set `status` to `rejected` or delete the row. The public page cannot edit or delete reviews because row-level security only allows reading approved rows and inserting a new one. The Supabase settings live in `web/js/reviews-config.js`; the database setup is in [`supabase-reviews.sql`](supabase-reviews.sql).

---

## 7. If something breaks

1. Do not keep editing on top of a broken page. Note what changed.
2. Check the browser console (right-click → Inspect → Console) for an error message; it usually names the file and line.
3. Revert the change (in git, or restore your backup) and preview again.
4. If you cannot fix it, send the exact error text and the page you were on to the support contact above.
