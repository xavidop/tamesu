package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"

	"github.com/xavidop/tamesu/target"
)

// EnvCDPURL names a browser that runs already (see CDP.URL) for the targets
// whose config names none.
const EnvCDPURL = "TAMESU_BROWSER_CDP_URL"

// Where a session opens its tab in a browser it attaches to.
const (
	// CDPContextNew is a browser context of the session's own (its own
	// cookies and storage), disposed of when the session ends. The default.
	CDPContextNew = "new"
	// CDPContextDefault is the browser's default context, shared with whatever
	// else uses that browser: what a hosted service ties its profile, proxy
	// or recording to.
	CDPContextDefault = "default"
)

// CDPContexts lists the values of CDP.Context.
var CDPContexts = []string{CDPContextNew, CDPContextDefault}

// cdpDiscoveryTimeout bounds the request for the browser's websocket address.
const cdpDiscoveryTimeout = 20 * time.Second

// CDP attaches the target to a browser that runs already (a container, a
// hosted browser, Chrome on another machine) over the DevTools protocol,
// instead of launching Chromium. URL and the header values are templates
// rendered with the run's scope, so a token is a {{secrets.NAME}}.
type CDP struct {
	// URL is the browser's DevTools endpoint. A ws:// or wss:// URL is the
	// websocket address and is used as it is. An http:// or https:// URL is
	// where the browser answers /json/version, which names the websocket
	// address. Empty means EnvCDPURL, then a Chromium of tamesu's own.
	URL string
	// Headers go with the websocket handshake and the /json/version request:
	// what a service that takes no token in the URL authenticates with.
	Headers map[string]string
	// Context is CDPContextNew (default) or CDPContextDefault.
	Context string
}

// cdpEndpoint is a resolved CDP: where to dial and what never to print.
type cdpEndpoint struct {
	// ws is the websocket address of the browser.
	ws      string
	headers http.Header
	// shown is the endpoint without its query or credentials, for messages.
	shown string
	// secrets are the parts of the address and the headers that an error
	// must not carry: a token is usually one of them.
	secrets []string
	// isolated is false when the session uses the browser's default context.
	isolated bool
}

// resolve renders the endpoint and finds the browser's websocket address. It
// returns nil when the target launches its own Chromium.
func (c CDP) resolve(ctx context.Context, run *target.RunContext) (*cdpEndpoint, error) {
	raw := c.URL
	if strings.TrimSpace(raw) == "" {
		raw = os.Getenv(EnvCDPURL)
	} else if run != nil && run.Render != nil {
		var err error
		if raw, err = run.Render(raw); err != nil {
			return nil, fmt.Errorf("url: %w", err)
		}
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	e := &cdpEndpoint{headers: http.Header{}}
	switch c.Context {
	case "", CDPContextNew:
		e.isolated = true
	case CDPContextDefault:
	default:
		return nil, fmt.Errorf("context %q is not one of %s", c.Context, strings.Join(CDPContexts, ", "))
	}
	names := make([]string, 0, len(c.Headers))
	for name := range c.Headers {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		value := c.Headers[name]
		if run != nil && run.Render != nil {
			var err error
			if value, err = run.Render(value); err != nil {
				return nil, fmt.Errorf("headers: %s: %w", name, err)
			}
		}
		e.headers.Set(name, value)
		e.hide(value)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		// The parse error would quote the address, token and all.
		return nil, errors.New("url is not an absolute ws://, wss://, http:// or https:// URL")
	}
	e.shown = shownURL(u)
	e.hideURL(u)
	switch u.Scheme {
	case "ws", "wss":
		e.ws = u.String()
	case "http", "https":
		dctx, cancel := context.WithTimeout(ctx, cdpDiscoveryTimeout)
		defer cancel()
		ws, err := discoverCDP(dctx, http.DefaultClient, u, e.headers)
		if err != nil {
			return nil, e.scrub(fmt.Errorf("%s: %w", e.shown, err))
		}
		e.hideURL(ws)
		e.ws = ws.String()
	default:
		return nil, fmt.Errorf("url scheme %q is not ws, wss, http or https", u.Scheme)
	}
	return e, nil
}

// allocator is the chromedp allocator that dials the endpoint. The address is
// final: nothing looks it up or rewrites its host.
func (e *cdpEndpoint) allocator(parent context.Context, dialTimeout time.Duration) (context.Context, context.CancelFunc) {
	return chromedp.NewAllocatorContext(parent, &cdpAllocator{endpoint: e, dialTimeout: dialTimeout})
}

// cdpAllocator attaches chromedp to the browser at an endpoint. It is
// chromedp's remote allocator with a transport that also takes the messages
// of browsers that are not Chrome (see lenientTransport).
type cdpAllocator struct {
	endpoint    *cdpEndpoint
	dialTimeout time.Duration
	wg          sync.WaitGroup
}

// Allocate satisfies chromedp.Allocator.
func (a *cdpAllocator) Allocate(ctx context.Context, opts ...chromedp.BrowserOption) (*chromedp.Browser, error) {
	if chromedp.FromContext(ctx) == nil {
		return nil, chromedp.ErrInvalidContext
	}
	// The connection has a context of its own: the session's pages are
	// closed over it before it is.
	wctx, hangUp := context.WithCancel(context.Background())
	a.wg.Go(func() {
		<-ctx.Done()
		_ = chromedp.Cancel(ctx)
		hangUp()
	})
	dialCtx := wctx
	if a.dialTimeout > 0 {
		var cancel context.CancelFunc
		dialCtx, cancel = context.WithTimeout(wctx, a.dialTimeout)
		defer cancel()
	}
	var dialOpts []remote.DialOption
	if len(a.endpoint.headers) > 0 {
		dialOpts = append(dialOpts, remote.WithConnHTTPHeader(a.endpoint.headers))
	}
	conn, err := remote.DialContext(dialCtx, a.endpoint.ws, dialOpts...)
	if err != nil {
		return nil, err
	}
	return chromedp.NewBrowserTransport(wctx, lenientTransport{conn}, opts...)
}

// Wait satisfies chromedp.Allocator.
func (a *cdpAllocator) Wait() { a.wg.Wait() }

// Attaches satisfies chromedp.Attacher: the browser runs already, so a
// context is a tab of it and not the owner of a process.
func (a *cdpAllocator) Attaches() bool { return true }

// lenientTransport gives an event that came without parameters the empty
// object Chrome sends. Kitesurf leaves "params" out of an event that has
// none (DOM.documentUpdated among them), and chromedp drops such a message,
// after which it never learns that the page has a document.
type lenientTransport struct{ chromedp.Transport }

func (t lenientTransport) Read(ctx context.Context, msg *cdproto.Message) error {
	if err := t.Transport.Read(ctx, msg); err != nil {
		return err
	}
	if msg.Method != "" && msg.ID == 0 && len(msg.Params) == 0 {
		msg.Params = append(msg.Params[:0], "{}"...)
	}
	return nil
}

// hide marks s as something an error must not carry.
func (e *cdpEndpoint) hide(s string) {
	if s != "" {
		e.secrets = append(e.secrets, s)
	}
}

// hideURL marks the query and the password of u, each as a whole and value by
// value: an error can quote the address or a part of it.
func (e *cdpEndpoint) hideURL(u *url.URL) {
	e.hide(u.RawQuery)
	for _, values := range u.Query() {
		for _, v := range values {
			e.hide(v)
		}
	}
	if pw, ok := u.User.Password(); ok {
		e.hide(pw)
	}
}

// scrub returns err without the endpoint's secrets in its text. The error it
// wraps stays reachable for errors.Is and errors.As.
func (e *cdpEndpoint) scrub(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	// Longest first, so a secret that contains another is replaced whole.
	secrets := append([]string(nil), e.secrets...)
	sort.Slice(secrets, func(i, j int) bool { return len(secrets[i]) > len(secrets[j]) })
	for _, s := range secrets {
		msg = strings.ReplaceAll(msg, s, "***")
	}
	if msg == err.Error() {
		return err
	}
	return &scrubbedError{msg: msg, err: err}
}

type scrubbedError struct {
	msg string
	err error
}

func (e *scrubbedError) Error() string { return e.msg }
func (e *scrubbedError) Unwrap() error { return e.err }

// shownURL is u without its query, fragment or credentials.
func shownURL(u *url.URL) string {
	c := url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}
	return c.String()
}

// discoverCDP asks the DevTools HTTP endpoint at base for the browser's
// websocket address (GET /json/version) and returns that address as it is
// reached from here: the browser reports the host it sees itself on, which
// behind a port mapping or a proxy is not the one to dial.
func discoverCDP(ctx context.Context, client *http.Client, base *url.URL, headers http.Header) (*url.URL, error) {
	prefix := strings.TrimSuffix(base.Path, "/")
	hosts := []string{base.Host}
	// Chrome refuses a DevTools request whose Host header is a name other
	// than localhost, so a name (a Compose service, a CI service container)
	// is tried by its address as well. Over TLS the name stays: a proxy
	// answers there, and its certificate is for the name.
	if base.Scheme == "http" {
		if ip := resolveIP(ctx, base.Host); ip != "" {
			hosts = append(hosts, ip)
		}
	}
	var lastErr error
	for _, host := range hosts {
		v := *base
		v.Host = host
		v.Path = prefix + "/json/version"
		raw, err := cdpVersion(ctx, client, v.String(), headers)
		if err != nil {
			lastErr = err
			continue
		}
		ws, err := url.Parse(raw)
		if err != nil || ws.Path == "" {
			lastErr = errors.New("/json/version names a webSocketDebuggerUrl that is not a URL")
			continue
		}
		ws.Scheme = "ws"
		if base.Scheme == "https" {
			ws.Scheme = "wss"
		}
		ws.Host, ws.User = host, base.User
		if prefix != "" && !strings.HasPrefix(ws.Path, prefix+"/") {
			ws.Path = prefix + ws.Path
		}
		if ws.RawQuery == "" {
			ws.RawQuery = base.RawQuery
		}
		return ws, nil
	}
	return nil, lastErr
}

// cdpVersion is one GET of /json/version; it returns webSocketDebuggerUrl.
func cdpVersion(ctx context.Context, client *http.Client, versionURL string, headers http.Header) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, versionURL, nil)
	if err != nil {
		return "", err
	}
	for name, values := range headers {
		req.Header[name] = append([]string(nil), values...)
	}
	resp, err := client.Do(req)
	if err != nil {
		var uerr *url.Error
		if errors.As(err, &uerr) {
			// Without the address, which the caller names (and scrubs).
			err = uerr.Err
		}
		return "", fmt.Errorf("GET /json/version: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("GET /json/version: %w", err)
	}
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("GET /json/version: HTTP %d%s", resp.StatusCode, excerptOf(string(body)))
	}
	var version struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.Unmarshal(body, &version); err != nil || version.WebSocketDebuggerURL == "" {
		return "", errors.New("GET /json/version: the answer has no webSocketDebuggerUrl; is this a DevTools endpoint?")
	}
	return version.WebSocketDebuggerURL, nil
}

// resolveIP returns hostport with its name resolved to an address, or "" when
// the host is an address or localhost already, or does not resolve.
func resolveIP(ctx context.Context, hostport string) string {
	host, port, err := net.SplitHostPort(hostport)
	if err != nil {
		host, port = hostport, ""
	}
	if host == "localhost" || net.ParseIP(host) != nil {
		return ""
	}
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(addrs) == 0 {
		return ""
	}
	ip := addrs[0].IP.String()
	if port == "" {
		if strings.Contains(ip, ":") {
			return "[" + ip + "]"
		}
		return ip
	}
	return net.JoinHostPort(ip, port)
}

// emulateLocale makes the page report locale: a browser that runs already was
// not started with --lang, so the language is set over the protocol instead.
func emulateLocale(locale string) chromedp.Action[chromedp.Void] {
	return func(ctx context.Context, t *chromedp.Target) (chromedp.Void, error) {
		ua, err := chromedp.Evaluate[string](`navigator.userAgent`)(ctx, t)
		if err != nil {
			return chromedp.Void{}, err
		}
		// The user agent stays what it is; the override is how the protocol
		// sets Accept-Language and navigator.language.
		if _, err := call(emulation.SetUserAgentOverride, emulation.SetUserAgentOverrideParams{UserAgent: ua, AcceptLanguage: locale})(ctx, t); err != nil {
			return chromedp.Void{}, err
		}
		return call(emulation.SetLocaleOverride, emulation.SetLocaleOverrideParams{Locale: strings.ReplaceAll(locale, "-", "_")})(ctx, t)
	}
}
