# Velocity app

A web app on Velocity: React pages served by Go, with sign up, sign in,
sign out, a welcome page, a dashboard, an error page, and a light and a dark theme.

## Run it

An app made with the installer is ready to run. In a plain clone of this
template:

```console
$ cp .env.example .env
$ bun install
$ bun run build
$ go run . db migrate
$ go run .
```

The app listens on http://localhost:4000. The first run writes an `APP_KEY`
to `.env`.

While you work on the frontend, `bun run watch` rebuilds it on each change,
styles and scripts; reload the page to see it. `bun run check` type-checks it.

`bun run build` is for development: the files keep their names, so a running
app serves the new ones. For production run `bun run build:prod`, which
minifies them and puts a hash in each name, then restart the app.

## What is where

| Path | What it holds |
|---|---|
| `main.go`, `config.go`, `drivers.go` | start-up, settings and the drivers `.env` picks from |
| `routes.go` | the page engine, the limits and the routes |
| `internal/account` | sign up, sign in, sign out, the dashboard handler and the check of each session |
| `internal/users` | the users table and password checks |
| `database/migrations` | the SQL migrations, one file per engine |
| `resources/views/app.html` | the HTML page every React page renders into |
| `pages.go` | the Error page for failed requests, the site icon and the first paint's theme |
| `resources/js/app.tsx` | the entry point: the fonts and the list of pages |
| `resources/js/pages` | the React pages |
| `resources/js/layouts`, `resources/js/components/ui` | the sign in layout and the shared components |
| `resources/js/hooks` | the theme, the page title and other small hooks |
| `resources/css/app.css` | Tailwind and the colours of both themes |
| `public/favicon.svg` | the site icon |

`/` shows guests the welcome page, `pages/Home.tsx`, with links to sign up and
sign in, and sends a signed-in user to the dashboard. Signing out leads back
to it.

The dashboard's numbers, tasks and activity are sample content, and links to
`#` are places for your own pages.

A failed request from a browser shows `pages/Error.tsx` with its status; any
other client gets JSON.

The theme follows the system until the toggle picks one, which the browser
keeps in local storage and in the `appearance` cookie. The server reads the
cookie for `/theme.css`, so a page opens in the right theme. The page
background colours are in three places: `app.css`, `app.html` and `pages.go`.

Inter and JetBrains Mono come from npm, and `bun run build` copies them to
`public/build/files`, so pages load nothing from another site. To use another
weight, add it to `app.tsx` and to the `fonts` script in `package.json`.

The session lives encrypted in the browser's cookie. Signing out signs the
user out on every device, and a copy of the cookie stops working too.
Routes in the pages group of `routes.go` get this from `auth.RequireLogin`
alone. It costs one read of the user on each signed-in request.

Cross-site form posts are refused by the router itself, so the forms carry no
token.

Sign in has these limits, in `internal/account/limits.go`. Each allows its
number at once and then refills at that rate:

| Who | Limit |
|---|---|
| browsers that signed in to the account before, together | 10 in 15 minutes |
| any other browser, and a known one past its limit | 10 a minute for each address, shared with sign up |
| | 10 in 15 minutes for each address and email |
| | 100 an hour for each email, over all addresses |

A browser is known by a sealed cookie, which holds the last 10 accounts for
180 days each and signs nobody in. So a stranger who guesses wrong does not
keep the owner out of a browser they used before. A stranger with several
addresses can still keep them from signing in on a new browser, for as long as
the guesses go on: add sign in help by mail when your app sends mail. A sign in
that cannot be counted is refused with a 503. The counts live in the memory of
one server, so each server counts on its own and a restart clears them. At 100,000 counts
the store is full and drops counts for new ones, nearly free ones first.

Behind a load balancer, set `WEB_PROXIES` to its address ranges. Without it all
visitors count as one address. Never put a range in it that visitors can come
from: they could then choose the address they count for.
