---
layout: ../../../layouts/DocsLayout.astro
title: Remote browsers
---

# Remote browsers

A [browser target](/docs/targets/browser/) launches a Chromium of its own. With `browser.cdp` it
attaches instead to a browser that runs already: a container next to the CI job, a hosted
browser service, Chrome on another machine, or an engine that is not Chrome at all, such as
[Kitesurf](#kitesurf). tamesu talks to it over the Chrome DevTools Protocol (CDP), the same
protocol it uses with the Chromium it launches, so the suite does not change: goals, expects,
actions, mocks, screenshots, the recording and the HAR all travel over that one connection.

```yaml
secrets:
  BROWSERLESS_TOKEN: env:BROWSERLESS_TOKEN

targets:
  web:
    type: browser
    url: https://staging.example.com/
    browser:
      cdp:
        url: "wss://production-sfo.browserless.io?token={{secrets.BROWSERLESS_TOKEN}}"
```

## The endpoint

| Key | What it is |
|---|---|
| `url` | The browser's DevTools endpoint. Templates apply, so a token is `{{secrets.NAME}}`. |
| `headers` | Headers sent when connecting, for a service that takes no token in the URL. Templates apply. |
| `context` | Where a session opens its tab: `new` (the default) or `default`. See [Sessions](#sessions). |

The `url` takes two forms:

- **`ws://` or `wss://`** is the websocket address itself and is used as it is. This is what a
  hosted service or Kitesurf gives you.
- **`http://` or `https://`** is where the browser answers `/json/version`, which is how Chrome
  tells a client its websocket address (it has a random id in it, so you cannot write it down in
  advance). tamesu asks, then dials the address it gets on the host you named: behind a port
  mapping or a proxy the browser reports a host of its own that is not reachable from outside.
  A query on the URL (a token) is kept.

`TAMESU_BROWSER_CDP_URL` names the browser for every browser target that sets no `cdp.url`. Use
it to run one suite both ways: a Chromium tamesu launches on your laptop, a container in CI.

```sh
TAMESU_BROWSER_CDP_URL=http://127.0.0.1:9222 tamesu run
```

## What is different from a launched Chromium

- **The browser has to reach your app.** The target's `url` is opened by the remote browser, so
  `localhost` means the machine the browser runs on. For a container on the same host, use
  `http://host.docker.internal:PORT/` (on Linux, start the container with
  `--add-host=host.docker.internal:host-gateway`, and have the app listen on an address the
  container can reach, not only `127.0.0.1`). In Compose or a CI service, use the service name.
  A hosted browser needs a URL it can reach from the internet, or a tunnel.
- **Nothing is launched or downloaded.** `TAMESU_CHROMIUM` and `tamesu run --headed` do not
  apply, and `tamesu doctor` no longer asks for a local Chromium when every browser target has
  a `cdp.url`.
- **Viewport and locale** are set over the protocol when the session starts, since the browser
  was started by someone else.
- **`engine: agent-browser` is not available.** That engine needs a Chromium tamesu launches;
  `tamesu validate` reports the combination.
- **`tamesu record browser`** always opens a window on your machine.
- **Tokens stay out of the output.** An error names the endpoint without its query and without
  the header values.

## Sessions

Every run of a test is one session: one connection to the endpoint and one tab. When the run
ends, tamesu closes its tab and hangs up. It never closes the browser.

With `context: new`, the default, the tab opens in a browser context of its own, with its own
cookies and storage, which is disposed of with the session. Runs that share one browser (a
container, your own Chrome) therefore start clean and do not see each other, the same as with a
launched Chromium.

With `context: default`, the tab opens in the browser's default context. Use it when:

- you attach to a Chrome you are signed in to and want that profile;
- a hosted service ties a feature to the default context (a saved profile, a proxy, its own
  session recording) and the feature does not show up otherwise. Such services give each
  connection a browser of its own, so no isolation is lost.

```yaml
browser:
  cdp: { url: "http://127.0.0.1:9222", context: default }
```

Runs are concurrent (`tamesu run --parallel N`), and each one connects. A hosted service usually
counts every connection as a session against your plan's concurrency, so set `--parallel` to
what the plan allows.

## Where to connect

| Browser | `cdp.url` | Authentication |
|---|---|---|
| [Chrome in a container](#chrome-in-a-container) | `http://127.0.0.1:9222` | none |
| [Your own Chrome](#your-own-chrome) | `http://127.0.0.1:9222` | none |
| [Kitesurf](#kitesurf) | `ws://127.0.0.1:8787/devtools/browser` | none locally; Cloudflare Access headers when deployed |
| [Cloudflare Browser Run](#cloudflare-browser-run) | `wss://api.cloudflare.com/client/v4/accounts/<ACCOUNT_ID>/browser-rendering/devtools/browser` | `Authorization` header |
| [Browserless](#browserless) | `wss://production-sfo.browserless.io?token=...` | token in the URL |
| [Browserbase](#browserbase) | `wss://connect.browserbase.com?apiKey=...` | API key in the URL |
| [Steel](#steel) | `wss://connect.steel.dev?apiKey=...` | API key in the URL |

tamesu's own tests run against Chrome over a DevTools port, and the
[browser-shop example](https://github.com/xavidop/tamesu/tree/main/examples/browser-shop) was run
against the `chromedp/headless-shell`, Kitesurf and self-hosted Browserless images. The hosted
services below are configured from their documentation and are not part of tamesu's CI; follow
the link in each section if a URL has changed.

### Chrome in a container

[`chromedp/headless-shell`](https://hub.docker.com/r/chromedp/headless-shell) is Chrome's
headless shell with the DevTools port open:

```sh
docker run -d --rm -p 127.0.0.1:9222:9222 chromedp/headless-shell:latest
```

```yaml
targets:
  web:
    type: browser
    url: http://host.docker.internal:8080/
    browser:
      cdp: { url: "http://127.0.0.1:9222" }
```

As a service of a GitHub Actions job, with the app started by the job itself:

```yaml
jobs:
  e2e:
    runs-on: ubuntu-latest
    services:
      chrome:
        image: chromedp/headless-shell:latest
        ports: ["9222:9222"]
        options: --add-host=host.docker.internal:host-gateway
    env:
      TAMESU_BROWSER_CDP_URL: http://127.0.0.1:9222
      APP_URL: http://host.docker.internal:8080
```

In Compose, name the service: `cdp: { url: "http://chrome:9222" }`. Chrome refuses a DevTools
request whose `Host` header is a name other than `localhost`, so tamesu resolves the name and
connects to the address. Give it the `http://` form for that reason, not a `ws://` one.

### Your own Chrome

Start Chrome with a DevTools port and a profile directory of its own (Chrome ignores the port
on your default profile):

```sh
google-chrome --remote-debugging-port=9222 --user-data-dir=/tmp/tamesu-chrome
```

```yaml
browser:
  cdp: { url: "http://127.0.0.1:9222" }
```

You then watch the run in that window. Add `context: default` to use what the profile is signed
in to. Whoever can reach the port controls the browser, so keep it on the loopback interface
and reach another machine through an SSH tunnel (`ssh -L 9222:127.0.0.1:9222 host`).

### Kitesurf

[Kitesurf](https://github.com/cloudflare/kitesurf) is an experimental browser engine from
Cloudflare that runs on Workers. It is not Chrome: it parses, styles, runs and renders pages
itself, and speaks CDP so that CDP clients can drive it. Its Docker image needs no Cloudflare
account and starts in under a second, which suits a CI job:

```sh
docker run -d --rm -p 127.0.0.1:8787:8787 ghcr.io/cloudflare/kitesurf
```

```yaml
targets:
  web:
    type: browser
    url: http://host.docker.internal:8080/
    browser:
      cdp: { url: "ws://127.0.0.1:8787/devtools/browser" }
```

`http://127.0.0.1:8787` works as well; Kitesurf answers `/json/version`.

A Kitesurf you deployed to your Cloudflare account has no authentication of its own, and its
README tells you to put Cloudflare Access in front of it. A CDP client then connects with an
[Access service token](https://developers.cloudflare.com/cloudflare-one/access-controls/service-credentials/service-tokens/),
sent as two headers:

```yaml
secrets:
  CF_ACCESS_CLIENT_ID: env:CF_ACCESS_CLIENT_ID
  CF_ACCESS_CLIENT_SECRET: env:CF_ACCESS_CLIENT_SECRET

targets:
  web:
    type: browser
    url: https://staging.example.com/
    browser:
      cdp:
        url: "wss://kitesurf.<your-subdomain>.workers.dev/devtools/browser"
        headers:
          CF-Access-Client-Id: "{{secrets.CF_ACCESS_CLIENT_ID}}"
          CF-Access-Client-Secret: "{{secrets.CF_ACCESS_CLIENT_SECRET}}"
```

What to expect:

- The browser-shop example passes against the image: the agent logs in, searches and adds to
  the cart, with screenshots, the recording and the HAR written as usual.
- It is a different engine. Pages can render differently from Chrome, so keep
  [visual baselines](/docs/targets/browser/#visual-regression) per browser, and a page that
  relies on a web platform feature Kitesurf does not have yet will fail there and pass in
  Chrome. Kitesurf's README says some DevTools features do not work yet.
- By default the engine blocks requests from a public page to loopback and private addresses.
  A page you open on a private address loads its own resources; set
  `KITESURF_ALLOW_PRIVATE_NETWORK=1` on the container only for pages you trust.
- Locally and in the image, page JavaScript runs in `workerd`, which is not a hardened sandbox.
  Open only sites you trust, and do not publish the port.

### Cloudflare Browser Run

[Browser Run](https://developers.cloudflare.com/browser-run/cdp/) (formerly Browser Rendering)
runs Chrome on Cloudflare's network and has a CDP endpoint. It takes an API token with the
*Browser Rendering - Edit* permission in a header:

```yaml
secrets:
  CLOUDFLARE_API_TOKEN: env:CLOUDFLARE_API_TOKEN

targets:
  web:
    type: browser
    url: https://staging.example.com/
    browser:
      cdp:
        url: "wss://api.cloudflare.com/client/v4/accounts/${CLOUDFLARE_ACCOUNT_ID}/browser-rendering/devtools/browser?keep_alive=600000"
        headers:
          Authorization: "Bearer {{secrets.CLOUDFLARE_API_TOKEN}}"
```

`keep_alive` is how long, in milliseconds, the browser stays up without commands.

### Browserless

[Browserless](https://docs.browserless.io/baas/connection-urls) takes the token in the URL.
Pick the region nearest to your app (`production-sfo`, `production-lon`, `production-ams`):

```yaml
browser:
  cdp: { url: "wss://production-sfo.browserless.io?token={{secrets.BROWSERLESS_TOKEN}}" }
```

The open-source image is the same service on your own machine, with the token you give it:

```sh
docker run -d --rm -p 127.0.0.1:3000:3000 -e TOKEN=choose-a-token ghcr.io/browserless/chromium
```

```yaml
browser:
  cdp: { url: "ws://127.0.0.1:3000?token={{secrets.BROWSERLESS_TOKEN}}" }
```

### Browserbase

[Browserbase](https://docs.browserbase.com/reference/api/connect) starts a session when you
connect with an API key. To use a session you created through its API (with a proxy, a saved
context or a region), add `&sessionId=...`, or pass the session's `connectUrl` as the URL:

```yaml
browser:
  cdp: { url: "wss://connect.browserbase.com?apiKey={{secrets.BROWSERBASE_API_KEY}}" }
```

### Steel

[Steel](https://docs.steel.dev/overview/authentication) works the same way: the API key in the
URL starts a session with default settings, and `&sessionId=...` attaches to one you created:

```yaml
browser:
  cdp: { url: "wss://connect.steel.dev?apiKey={{secrets.STEEL_API_KEY}}" }
```

### Anything else that speaks CDP

A service that is not listed works if it gives you a CDP websocket address, which is what
Puppeteer calls `browserWSEndpoint` and what Playwright's `connectOverCDP` takes. When the
address comes from an API call (create a session, read its websocket URL), make the call in
the CI job and hand the result over:

```sh
export TAMESU_BROWSER_CDP_URL="$(./create-browser-session.sh)"
tamesu run
```

A Playwright server (`browserType.connect`, a `/playwright` path) and a Selenium or WebDriver
endpoint are different protocols and do not work.

## When it does not connect

| The error says | What to check |
|---|---|
| `connect to ...: connection refused` or a timeout | The address and the port, and that the port is published where tamesu runs. |
| `GET /json/version: ... no webSocketDebuggerUrl` | The `http://` URL is not a DevTools endpoint. A hosted service wants its `wss://` URL. |
| `websocket handshake failed: unexpected status "401 Unauthorized"`, or `GET /json/version: HTTP 401` or `403` | The token or the `headers`. |
| `open http://127.0.0.1...: ... net::ERR_CONNECTION_REFUSED`, or the first page times out | The browser cannot reach the app from where it runs. See [above](#what-is-different-from-a-launched-chromium). |
| `engine agent-browser needs a Chromium tamesu launches` | Remove `engine`, or `cdp` (and `TAMESU_BROWSER_CDP_URL`). |
