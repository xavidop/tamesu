package browser

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xavidop/tamesu/target"
)

// devtools is a fake DevTools HTTP endpoint: it answers /json/version below
// prefix the way Chrome does, naming a websocket address on the host Chrome
// sees itself on.
func devtools(t *testing.T, prefix string, seen *http.Header) *url.URL {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc(prefix+"/json/version", func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			*seen = r.Header.Clone()
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"Browser": "Chrome/140.0", "webSocketDebuggerUrl": "ws://0.0.0.0:9222/devtools/browser/abc-123"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	return u
}

func TestDiscoverCDP(t *testing.T) {
	ctx := context.Background()

	t.Run("the address is the one reached from here", func(t *testing.T) {
		var seen http.Header
		base := devtools(t, "", &seen)
		base.RawQuery = "token=s3cret"
		ws, err := discoverCDP(ctx, http.DefaultClient, base, http.Header{"Authorization": {"Bearer abc"}})
		require.NoError(t, err)
		assert.Equal(t, "ws://"+base.Host+"/devtools/browser/abc-123?token=s3cret", ws.String(), "the host the browser reported is replaced and the token goes along")
		assert.Equal(t, "Bearer abc", seen.Get("Authorization"), "the headers go with the request")
	})

	t.Run("a path prefix is kept", func(t *testing.T) {
		base := devtools(t, "/chrome", nil)
		base.Path = "/chrome/"
		ws, err := discoverCDP(ctx, http.DefaultClient, base, nil)
		require.NoError(t, err)
		assert.Equal(t, "ws://"+base.Host+"/chrome/devtools/browser/abc-123", ws.String())
	})

	t.Run("https becomes wss", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/json/version", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, `{"webSocketDebuggerUrl":"ws://127.0.0.1:9222/devtools/browser/abc-123"}`)
		})
		srv := httptest.NewTLSServer(mux)
		t.Cleanup(srv.Close)
		base, _ := url.Parse(srv.URL)
		ws, err := discoverCDP(ctx, srv.Client(), base, nil)
		require.NoError(t, err)
		assert.Equal(t, "wss://"+base.Host+"/devtools/browser/abc-123", ws.String())
	})

	t.Run("not a DevTools endpoint", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/denied/json/version" {
				http.Error(w, "who are you", http.StatusForbidden)
				return
			}
			_, _ = io.WriteString(w, `<html>hello</html>`)
		}))
		t.Cleanup(srv.Close)
		base, _ := url.Parse(srv.URL)
		_, err := discoverCDP(ctx, http.DefaultClient, base, nil)
		assert.ErrorContains(t, err, "no webSocketDebuggerUrl")
		base.Path = "/denied"
		_, err = discoverCDP(ctx, http.DefaultClient, base, nil)
		assert.ErrorContains(t, err, "HTTP 403: who are you")
	})
}

// oneMessage is a transport that reads the message it holds.
type oneMessage struct {
	chromedp.Transport
	msg cdproto.Message
}

func (o oneMessage) Read(_ context.Context, msg *cdproto.Message) error {
	*msg = o.msg
	return nil
}

func TestLenientTransport(t *testing.T) {
	read := func(in cdproto.Message) cdproto.Message {
		var out cdproto.Message
		require.NoError(t, lenientTransport{oneMessage{msg: in}}.Read(context.Background(), &out))
		return out
	}
	// Kitesurf sends an event that has no parameters without "params".
	bare := read(cdproto.Message{Method: "DOM.documentUpdated", SessionID: "s1"})
	assert.Equal(t, "{}", string(bare.Params))
	_, err := cdproto.UnmarshalMessage(&bare)
	assert.NoError(t, err, "chromedp reads the event now")

	event := read(cdproto.Message{Method: "Page.loadEventFired", Params: []byte(`{"timestamp":1}`)})
	assert.JSONEq(t, `{"timestamp":1}`, string(event.Params), "an event with parameters is left alone")
	reply := read(cdproto.Message{ID: 7, Result: []byte(`{}`)})
	assert.Empty(t, reply.Params, "and so is the answer to a command")
}

func TestResolveIP(t *testing.T) {
	ctx := context.Background()
	assert.Empty(t, resolveIP(ctx, "127.0.0.1:9222"), "an address stays")
	assert.Empty(t, resolveIP(ctx, "localhost:9222"), "Chrome takes localhost")
	assert.Empty(t, resolveIP(ctx, "[::1]:9222"))
	assert.Empty(t, resolveIP(ctx, "no-such-host.invalid:9222"), "a name that does not resolve is left to fail as it is")
}

func TestCDPResolve(t *testing.T) {
	ctx := context.Background()
	run := &target.RunContext{Render: func(s string) (string, error) {
		if strings.Contains(s, "{{secrets.MISSING}}") {
			return "", errors.New("no secret MISSING")
		}
		return strings.ReplaceAll(s, "{{secrets.TOKEN}}", "s3cret"), nil
	}}

	t.Run("none: tamesu launches Chromium", func(t *testing.T) {
		t.Setenv(EnvCDPURL, "")
		e, err := CDP{Headers: map[string]string{"X": "y"}}.resolve(ctx, run)
		require.NoError(t, err)
		assert.Nil(t, e)
	})

	t.Run("a websocket address is used as it is", func(t *testing.T) {
		e, err := CDP{URL: "wss://browser.example.com/devtools/browser?token={{secrets.TOKEN}}", Headers: map[string]string{"CF-Access-Client-Secret": "{{secrets.TOKEN}}-header"}}.resolve(ctx, run)
		require.NoError(t, err)
		assert.Equal(t, "wss://browser.example.com/devtools/browser?token=s3cret", e.ws)
		assert.Equal(t, "wss://browser.example.com/devtools/browser", e.shown)
		assert.Equal(t, "s3cret-header", e.headers.Get("CF-Access-Client-Secret"))
		assert.True(t, e.isolated, "a browser context of the session's own by default")

		err = e.scrub(errors.New(`could not dial "wss://browser.example.com/devtools/browser?token=s3cret": 403 (sent s3cret-header)`))
		assert.Equal(t, `could not dial "wss://browser.example.com/devtools/browser?***": 403 (sent ***)`, err.Error())
		wrapped := e.scrub(errors.Join(context.DeadlineExceeded, errors.New("token=s3cret")))
		assert.NotContains(t, wrapped.Error(), "s3cret")
		assert.ErrorIs(t, wrapped, context.DeadlineExceeded, "the cause is still there")
	})

	t.Run("the environment names the browser when the config does not", func(t *testing.T) {
		t.Setenv(EnvCDPURL, "ws://127.0.0.1:8787/devtools/browser")
		e, err := CDP{Context: CDPContextDefault}.resolve(ctx, run)
		require.NoError(t, err)
		assert.Equal(t, "ws://127.0.0.1:8787/devtools/browser", e.ws)
		assert.False(t, e.isolated)
		e, err = CDP{URL: "ws://10.0.0.5:9222/devtools/browser/x"}.resolve(ctx, run)
		require.NoError(t, err)
		assert.Equal(t, "ws://10.0.0.5:9222/devtools/browser/x", e.ws, "the config wins")
	})

	t.Run("an http address is looked up", func(t *testing.T) {
		base := devtools(t, "", nil)
		e, err := CDP{URL: base.String()}.resolve(ctx, run)
		require.NoError(t, err)
		assert.Equal(t, "ws://"+base.Host+"/devtools/browser/abc-123", e.ws)
	})

	t.Run("errors keep the token out", func(t *testing.T) {
		for name, tc := range map[string]struct {
			cdp  CDP
			want string
		}{
			"scheme":   {CDP{URL: "ftp://browser.example.com/?token={{secrets.TOKEN}}"}, `url scheme "ftp" is not ws, wss, http or https`},
			"relative": {CDP{URL: "browser.example.com:9222?token={{secrets.TOKEN}}"}, "url is not an absolute"},
			"context":  {CDP{URL: "ws://127.0.0.1:1/", Context: "incognito"}, `context "incognito" is not one of new, default`},
			"secret":   {CDP{URL: "ws://127.0.0.1:1/?token={{secrets.MISSING}}"}, "url: no secret MISSING"},
			"header":   {CDP{URL: "ws://127.0.0.1:1/", Headers: map[string]string{"Authorization": "{{secrets.MISSING}}"}}, "headers: Authorization: no secret MISSING"},
			"refused":  {CDP{URL: "http://127.0.0.1:1/?token={{secrets.TOKEN}}"}, "http://127.0.0.1:1/: GET /json/version"},
		} {
			_, err := tc.cdp.resolve(ctx, run)
			require.ErrorContains(t, err, tc.want, name)
			assert.NotContains(t, err.Error(), "s3cret", name)
		}
	})
}

func TestCDPStartErrors(t *testing.T) {
	run := &target.RunContext{Render: func(s string) (string, error) { return strings.ReplaceAll(s, "{{secrets.TOKEN}}", "s3cret"), nil }}

	_, err := New("web", Config{URL: "http://127.0.0.1:1/", Engine: EngineAgentBrowser, CDP: CDP{URL: "ws://127.0.0.1:1/devtools/browser?token={{secrets.TOKEN}}"}}).Start(context.Background(), run)
	require.ErrorContains(t, err, "engine agent-browser needs a Chromium tamesu launches")
	assert.NotContains(t, err.Error(), "s3cret")

	// Nothing listens there: the error names the endpoint, not its token.
	_, err = New("web", Config{URL: "http://127.0.0.1:1/", StepTimeout: 5 * time.Second, CDP: CDP{URL: "ws://127.0.0.1:1/devtools/browser?token={{secrets.TOKEN}}"}}).Start(context.Background(), run)
	require.ErrorContains(t, err, "browser web: connect to ws://127.0.0.1:1/devtools/browser")
	assert.NotContains(t, err.Error(), "s3cret")
}

// runningChromium starts a Chromium that listens on a DevTools port, the way
// a container or a hosted browser does, and returns its HTTP endpoint.
func runningChromium(t *testing.T) string {
	t.Helper()
	exec, err := FindChromium(context.Background(), "", false)
	if err != nil {
		t.Skip("no Chromium on this machine:", err)
	}
	port, err := freePort()
	require.NoError(t, err)
	opts := []chromedp.ExecAllocatorOption{
		chromedp.ExecPath(exec), chromedp.NoFirstRun, chromedp.NoDefaultBrowserCheck, chromedp.DisableGPU, chromedp.Headless,
		chromedp.Flag("disable-dev-shm-usage", true), remote.WebSocket, chromedp.Flag("remote-debugging-port", strconv.Itoa(port)),
	}
	if os.Geteuid() == 0 {
		opts = append(opts, chromedp.NoSandbox)
	}
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	bctx, cancelBrowser := chromedp.NewContext(allocCtx)
	t.Cleanup(func() { cancelBrowser(); cancelAlloc() })
	require.NoError(t, chromedp.Do(bctx, chromedp.Sleep(0)))
	return "http://127.0.0.1:" + strconv.Itoa(port)
}

// pagesOf lists the URLs of the pages open in the browser at endpoint.
func pagesOf(t *testing.T, endpoint string) []string {
	t.Helper()
	resp, err := http.Get(endpoint + "/json/list")
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	var targets []struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&targets))
	var urls []string
	for _, tg := range targets {
		if tg.Type == "page" {
			urls = append(urls, tg.URL)
		}
	}
	return urls
}

func TestCDPSession(t *testing.T) {
	srv := server(t)
	endpoint := runningChromium(t)
	ctx := context.Background()

	u, _ := url.Parse(srv.URL)
	state := filepath.Join(t.TempDir(), "state.json")
	require.NoError(t, os.WriteFile(state, []byte(`{"cookies":[{"name":"session","value":"first","domain":"`+u.Hostname()+`","path":"/"}]}`), 0o600))
	page, sess, dir := start(t, srv, Config{Viewport: "1000x700", Locale: "fr-FR", StorageState: state, Recording: RecordingOff, CDP: CDP{URL: endpoint}})
	obs, err := page.Observe(ctx, true)
	require.NoError(t, err)
	assert.Equal(t, "Mochi Shoes", obs.Title)
	assert.True(t, strings.HasPrefix(string(obs.Screenshot), "\x89PNG"))
	require.NoError(t, page.Click(ctx, refOf(t, obs, `button "Add to cart"`)))
	count, err := page.Eval(ctx, `document.getElementById('count').textContent`)
	require.NoError(t, err)
	assert.Equal(t, "1", count)

	width, err := page.Eval(ctx, `window.innerWidth`)
	require.NoError(t, err)
	assert.EqualValues(t, 1000, width, "the viewport is set over the protocol")
	lang, err := page.Eval(ctx, `navigator.language`)
	require.NoError(t, err)
	assert.Equal(t, "fr-FR", lang, "and so is the locale, which a launched Chromium gets from --lang")

	// The storage state went into the session's own browser context: a
	// second session in the same browser does not have its cookie.
	text, err := page.Text(ctx)
	require.NoError(t, err)
	assert.Contains(t, text, "cookie first", "the storage state is loaded over the protocol")
	other, otherSess, _ := start(t, srv, Config{Recording: RecordingOff, CDP: CDP{URL: endpoint}})
	text, err = other.Text(ctx)
	require.NoError(t, err)
	assert.NotContains(t, text, "cookie first", "sessions do not share a browser context")
	assert.Len(t, pagesOf(t, endpoint), 3, "the browser's own tab and one per session")

	_, err = otherSess.Close(ctx)
	require.NoError(t, err)
	art, err := sess.Close(ctx)
	require.NoError(t, err)
	assert.Contains(t, art.Files, HARFile)
	assert.FileExists(t, dir+"/"+HARFile)
	assert.Positive(t, art.Metrics["requests"])

	// The browser outlives the sessions, without their tabs.
	assert.Eventually(t, func() bool { return len(pagesOf(t, endpoint)) == 1 }, 5*time.Second, 50*time.Millisecond, "the sessions closed their tabs and left the browser running")
}

func TestCDPDefaultContext(t *testing.T) {
	srv := server(t)
	endpoint := runningChromium(t)
	ctx := context.Background()
	shared := CDP{URL: endpoint, Context: CDPContextDefault}

	page, _, _ := start(t, srv, Config{Recording: RecordingOff, CDP: shared})
	_, err := page.Eval(ctx, `document.cookie = 'session=first; path=/'`)
	require.NoError(t, err)
	other, _, _ := start(t, srv, Config{Recording: RecordingOff, CDP: shared})
	text, err := other.Text(ctx)
	require.NoError(t, err)
	assert.Contains(t, text, "cookie first", "the default context is the browser's one profile")
}
