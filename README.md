# Aquamor Purified Drinking Water

One-page website for **Aquamor Purified Drinking Water**, Musindi Road, Ngara, Nairobi, plus a small Go/SQLite API for products, orders and customer reviews.

- `web/` — the public site: plain HTML, CSS and JavaScript. No build step.
- `backend/` — Go API and SQLite persistence.
- `docs/status.md` — project status, client decisions and open issues.
- [`docs/client-information-needed.md`](docs/client-information-needed.md) — client-facing sheet of the confirmed details and the domain/payment items still needed before launch (PDF: [`docs/client-information-needed.pdf`](docs/client-information-needed.pdf), for emailing).
- [`docs/how-to-request-a-change.md`](docs/how-to-request-a-change.md) — one-page guide for the client: how to ask for text, price and photo changes (no terminal needed).
- [`docs/how-to-update-your-site.md`](docs/how-to-update-your-site.md) — maintainer guide: editing text, prices and photos, previewing and publishing.
- [`docs/maintenance-log.md`](docs/maintenance-log.md) — dated record of client decisions, requests and site changes.
- [`docs/deployment.md`](docs/deployment.md) — server setup, TLS, backups, updates and launch runbook.
- [`docs/go-live-runbook.md`](docs/go-live-runbook.md) — ordered launch-day sequence for the domain, DNS, TLS, verification and handover, with an owner for each step.
- [`docs/client-review-message.md`](docs/client-review-message.md) — ready-to-send message with the preview link and the remaining client questions.
- [`docs/client-call-script.md`](docs/client-call-script.md) — plain-language phone script: what to ask for at each step, the likely client questions and short answers.
- [`docs/launch-checklist.md`](docs/launch-checklist.md) — what to check before and after the public launch.

## Live static site

A static copy of `web/` is published from the `gh-pages` branch. It serves the live site at <https://aquamorwater.co.ke> and the preview at <https://ibraah007.github.io/aquamor-web/>. Orders still hand off to WhatsApp, and website reviews on this deployment are stored in Supabase (public project settings in `web/js/reviews-config.js`, database setup in [`docs/supabase-reviews.sql`](docs/supabase-reviews.sql)). The Go API, admin orders page and online payment pages only run when the site is self-hosted behind Caddy.

## Run it

### Static site only

```sh
cd web
python3 -m http.server 8000
```

Open <http://localhost:8000>. You can also open `web/index.html` directly, but a local server is better for testing.

### Full app (site + API)

Run from the repository root so the database and `web/` resolve correctly:

```sh
ADMIN_TOKEN="choose-a-long-random-token" go run ./backend/cmd/server
```

Open <http://localhost:8080>. The defaults are `ADDR=127.0.0.1:8080`, `DB_PATH=./aquamor.db` and `WEB_DIR=web`; override them when the layout differs. The app binds to loopback, so use a reverse proxy for public traffic (see [`docs/deployment.md`](docs/deployment.md)).

The `ADMIN_TOKEN` is only needed to read customer orders. Without it the orders endpoint deliberately refuses to expose customer data.

### Tests

```sh
go test ./...
```

CI also runs `go test -race ./...`, `go vet ./...`, `gofmt`, JavaScript syntax checks and deployment-script syntax checks.

## Repository layout

```
aquamor-web/
├── web/
│   ├── index.html
│   ├── price-card.html      # printable A4 price card for the shop counter
│   ├── payment.html         # hosted-checkout return page (noindex)
│   ├── admin.html           # private orders page (ADMIN_TOKEN, noindex)
│   ├── css/
│   │   ├── styles.css      # layout, colours, light/dark mode, mobile nav
│   │   ├── photos.css      # one class per photo (WebP with JPEG fallback)
│   │   └── admin.css       # orders page: login, stats, filters, order cards
│   ├── js/
│   │   ├── order.js        # order builder + label designer
│   │   ├── planner.js      # weekly refill planner
│   │   ├── gallery.js      # fading banners, moving photo reel, filters, lightbox
│   │   ├── site.js         # mobile navigation
│   │   ├── payment.js      # confirms the checkout result on payment.html
│   │   ├── admin.js        # admin orders page: token login, list, filters, CSV
│   │   └── i18n.js         # English/Swahili, open/closed status, copy, optional quotes
│   ├── assets/img/         # JPG + WebP photos, social preview, icons
│   └── README.md           # front-end details and edit points
├── backend/
│   ├── cmd/server/main.go
│   └── internal/
│       ├── catalog/        # single source of truth for products and prices
│       ├── db/             # SQLite connection and schema
│       ├── handlers/       # products + orders HTTP handlers
│       └── models/
├── deploy/
│   ├── Caddyfile           # TLS reverse-proxy example
│   ├── aquamor.service     # systemd unit
│   ├── aquamor.env.example # server environment variables
│   ├── backup.sh           # online SQLite backup
│   └── smoke-test.sh       # post-deploy checks
├── scripts/
│   └── set-domain.sh       # replace the domain placeholders
├── docs/
│   ├── status.md
│   ├── deployment.md                 # server, TLS, backups and launch runbook
│   ├── launch-checklist.md           # pre/post-launch checks
│   ├── how-to-update-your-site.md   # maintainer guide (text, prices, photos, publishing)
│   ├── how-to-request-a-change.md   # client-facing change-request sheet
│   ├── client-information-needed.md # confirmed details and remaining launch items
│   ├── client-information-needed.pdf # the same sheet as a PDF for emailing
│   ├── client-review-message.md     # ready-to-send review message with the preview link
│   ├── client-call-script.md        # plain-language phone script for the launch items
│   ├── go-live-runbook.md           # ordered launch-day sequence for domain, DNS and TLS
│   └── maintenance-log.md           # dated client decisions, requests and changes
└── aquamor.db              # local development database (not for production)
```

## API

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/v1/health` | Health check |
| GET | `/api/v1/products` | Available products and prices |
| POST | `/api/v1/orders` | Create an order; prices are calculated on the server |
| GET | `/api/v1/orders/all` | List orders; requires `Authorization: Bearer <ADMIN_TOKEN>` |
| GET | `/api/v1/reviews` | Approved customer reviews (public) |
| POST | `/api/v1/reviews` | Submit a review; saved as pending, rate limited per IP |
| GET | `/api/v1/reviews/all` | List reviews, pending first; supports `limit`, `offset` and `status`; requires the admin token |
| PATCH | `/api/v1/reviews/{id}` | Approve or reject a review; requires the admin token |

### Create an order

```sh
curl -X POST http://localhost:8080/api/v1/orders \
  -H 'Content-Type: application/json' \
  -d '{
    "customer_name": "Amina Wanjiku",
    "customer_phone": "0722000111",
    "delivery_estate": "Parklands",
    "delivery_address": "Oloitoktok Road",
    "items": [
      { "product_id": 1, "bottle_option": "swap", "quantity": 2 }
    ]
  }'
```

`unit_price` and `subtotal` in the request are ignored. The server reads the price from `backend/internal/catalog/catalog.go`, so a tampered client cannot lower the total.

Use `bottle_option: "swap"` or `"not_applicable"` for a refill, and `"not_applicable"` for the 20L bottles. `"new_purchase"` is rejected for refills because their new-bottle price has not been confirmed.

### Read orders

```sh
curl -H "Authorization: Bearer $ADMIN_TOKEN" http://localhost:8080/api/v1/orders/all
```

If `ADMIN_TOKEN` is unset, the endpoint returns `503` and does not expose customer names, phones or addresses. If it is set but the token is missing or wrong, it returns `401`.

Staff can also use the private orders page at `/admin.html`. It asks for `ADMIN_TOKEN`, keeps it in the browser tab only, shows the saved orders with their line items and payment state, and exports the filtered list to CSV. The same page lists customer reviews and lets staff approve or reject them. The page is `noindex`, not linked from the public site, and the token must only be entered over HTTPS.

### Moderate reviews

On the live static site, website reviews are stored in Supabase and appear immediately. To hide one, open the Supabase dashboard → **Table Editor** → `reviews`, then set `status` to `rejected` or delete the row. The anon key in the page can only read approved reviews and insert a new one; it cannot edit or delete.

A self-hosted Go deployment uses moderation instead: a submitted review is saved as `pending` and is not shown to visitors. Approve it from the admin page, or with the API:

```sh
curl -X PATCH http://localhost:8080/api/v1/reviews/1 \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"status":"approved"}'
```

Use `"rejected"` to hide a review. Public submissions are limited to five per minute per IP address and include a hidden honeypot field for bots. The public endpoint only returns approved reviews.

**HTTPS is required for remote use.** The Go server listens with plain HTTP (`http.ListenAndServe`), which is fine for `localhost`. Before deploying it anywhere remote, put it behind a TLS-terminating reverse proxy (for example Caddy, nginx or a cloud load balancer) and block direct access to port 8080. Otherwise the `Authorization: Bearer` token and the customer names, phones and addresses returned by this endpoint travel in cleartext.

## What changed after importing the downloaded site

The original snapshot was a standalone marketing page. It is now the `web/` front end of this repository, with these fixes applied:

- **Order builder:** scoped the order tabs so the gallery filters no longer crash it (`TypeError: … reading 'map'`).
- **Mobile navigation:** added an accessible menu toggle; the nav is no longer simply hidden below 1000px.
- **Swahili messages:** product names and Delivery/Pickup are now translated in the WhatsApp text, not only in the page.
- **Estimated total:** relabelled as “Estimated total (listed items)” and an explicit note says bottled-water prices are confirmed on WhatsApp.
- **Label designer:** text is measured and shrunk to fit the label; the default preview is no longer clipped.
- **Accessibility:** `aria-live` on the cart, translated `aria-label`s, skip link, keyboard-friendly menu, no-JS fallback for ordering.
- **Social/search:** added `og:image` (1200×630), `og:url`, `og:site_name`, Twitter card, canonical URL, favicon, apple-touch icon; added `url`, `image`, `priceRange` and `areaServed` to the structured data.
- **Performance:** WebP versions of all photos with JPEG fallback; responsive 480w/800w variants for the gallery and banners; gallery and below-the-fold banner images are lazy-loaded; the first hero image is preloaded with its responsive source set; fonts now load the 700 weight the CSS already used.
- **Phone safe areas:** the safe-area inset is applied to the sticky header/footer rather than the root element, avoiding a strip of content above the header on notched phones.
- **Status:** the open/closed line refreshes every minute, not only on page load.
- **Go server:** now serves `web/`; the API uses server-side prices, a transaction, size/quantity validation, and a protected orders list. SQLite uses WAL and a busy timeout.
- **Order capture and admin view:** the order builder now saves each order to `POST /api/v1/orders` before handing off to WhatsApp (and only remembers a save after a successful response). The private `/admin.html` page lists saved orders with line items and payment state, supports search and filters, and exports CSV.
- **Customer reviews:** visitors can leave a name, a 1–5 star rating and a comment in the Reviews section. On the live GitHub Pages site reviews are stored in Supabase and appear immediately; `web/js/reviews-config.js` holds the public project URL and anon key, and row-level security only allows reading approved reviews and inserting a new one. On the self-hosted Go build they are saved as pending and approved on `/admin.html`. The WhatsApp fallback is gone.
- **Interaction and reviews:** each photo section changes its background automatically every 5 seconds, with a brighten-in fade and a hover brightness lift; gallery tiles get a light sweep on hover. The hidden testimonial placeholder is now a three-card Google review section with the public rating, and the contact section has a Facebook/TikTok follow card.
- **Header and gallery:** the navigation links are grouped next to the language switch and "Order now" instead of being spread across the middle of the header. The gallery is now a slow right-to-left reel with a Pause button, and it pauses on hover, focus, off-screen and reduced-motion.

## Before going live

Use [`docs/deployment.md`](docs/deployment.md) for the server and TLS steps, and [`docs/launch-checklist.md`](docs/launch-checklist.md) for the full go-live list.

- The canonical URL, `og:image` URL, `web/robots.txt` and `web/sitemap.xml` use the client's preferred domain, `https://aquamorwater.co.ke/`. Run `./scripts/set-domain.sh <domain>` if a different final domain is chosen.
- The client confirmed the remaining business facts on 16 November 2026 (prices, customisation charges and minimum order, dispenser cleaning, delivery areas, business name and tagline, purification steps, bottle sizes, bottle purchase prices, pumps, domain). See `docs/status.md` section 27 and the maintenance log.
- Orders are saved through `POST /api/v1/orders` and WhatsApp remains the final hand-off. Staff read and export them from `/admin.html`; set a strong `ADMIN_TOKEN` and serve the page only over HTTPS.
- Keep `web/js/order.js` (`PRICE`), `web/js/planner.js` (`SIZES`) and `backend/internal/catalog/catalog.go` in sync until prices come from one API; the printable card in [web/price-card.html](web/price-card.html) repeats the confirmed refill and bottle prices.
- Decide whether to add privacy-friendly analytics and a short privacy note (the API stores name, phone and address if it is used).
- Test on a real iPhone and a low-end Android phone before announcing the domain.
