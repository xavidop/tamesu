package config

import (
	"github.com/ohler55/ojg/jp"
	"github.com/xavidop/tamesu/assert"
	"github.com/xavidop/tamesu/target"
	"net"
	"os"
	"path/filepath"
	"time"

	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/xavidop/mamori"
	"gopkg.in/yaml.v3"
)

var (
	viewportRe = regexp.MustCompile(`^\d+x\d+$`)
	e164Re     = regexp.MustCompile(`^\+[1-9]\d{6,14}$`)
	// realtimeURLRe accepts the schemes a websocket handshake can use.
	realtimeURLRe = regexp.MustCompile(`^(wss?|https?)://`)
	// grpcURLRe is the grpc target's address form.
	grpcURLRe = regexp.MustCompile(`^grpcs?://[^/]+$`)
	e164PatRe = regexp.MustCompile(`^\+[0-9*]+$`)
	dtmfRe    = regexp.MustCompile(`^[0-9A-Da-d*#]+$`)
)

// Enumerations the validator checks.
var (
	StreamingModes = []string{"none", "sse", "websocket"}
	VoiceModes     = []string{"text", "audio"}
	// TranscriptSources are the livekit audio-mode transcript_source values.
	TranscriptSources = []string{"auto", "agent", "stt"}
	SIPDirections     = []string{"outbound", "inbound"}
	JudgeScales       = []string{"binary", "1-5"}
	CallEnders        = []string{"agent", "caller", "timeout", "error", "no_answer", "busy"}
	LineQualities     = []string{"pstn", "mobile_poor", "voip_good"}
	ReporterNames     = []string{"console", "junit", "json", "html", "markdown", "github", "slack", "sarif"}
	GenkitPlugins     = []string{"googlegenai", "anthropic", "openai", "ollama", "deepgram", "elevenlabs", "cartesia", "soniox", "assemblyai", "azure", "rime", "googlespeech", "speechmatics", "gladia", "evaluators"}
	ScriptStepKinds   = []string{"wait_for", "dtmf", "say"}
	// SIPTransports are the sip.trunk.transport values.
	SIPTransports = []string{"auto", "udp", "tcp", "tls"}
)

// targetFieldTypes maps each type-specific target field to the type it
// belongs to, so a field on the wrong kind of target earns a warning.
var targetFieldTypes = map[string][]string{
	"browser": {TargetBrowser}, "auth": {TargetBrowser}, "allowed_domains": {TargetBrowser},
	"app": {TargetDesktop}, "desktop": {TargetDesktop},
	"method": {TargetREST}, "headers": {TargetREST, TargetRealtime, TargetGRPC, TargetPipecat, TargetTwilio, TargetMCP, TargetA2A, TargetVoice}, "request": {TargetREST}, "response": {TargetREST}, "streaming": {TargetREST}, "session": {TargetREST, TargetGRPC, TargetLiveKit, TargetSIP, TargetRealtime, TargetPipecat, TargetModel, TargetTwilio, TargetMCP, TargetA2A, TargetVoice},
	"api_key": {TargetLiveKit}, "api_secret": {TargetLiveKit}, "token": {TargetLiveKit}, "identity": {TargetLiveKit}, "room": {TargetLiveKit}, "dispatch": {TargetLiveKit},
	"agent_identity_prefix": {TargetLiveKit}, "mode": {TargetLiveKit, TargetRealtime, TargetPipecat}, "data_topic": {TargetLiveKit}, "join_timeout": {TargetLiveKit},
	"transcript_source": {TargetLiveKit, TargetVoice}, "audio": {TargetVoice}, "messages": {TargetVoice},
	"direction": {TargetSIP}, "to": {TargetSIP, TargetTwilio}, "from": {TargetSIP, TargetTwilio}, "trunk_id": {TargetSIP}, "ring_timeout": {TargetSIP},
	"max_call_duration": {TargetSIP}, "trigger": {TargetSIP},
	"model": {TargetRealtime, TargetModel, TargetMCP}, "session_update": {TargetRealtime}, "protocol": {TargetRealtime, TargetREST}, "done_tool": {TargetRealtime, TargetModel, TargetMCP}, "turn_timeout": {TargetRealtime, TargetGRPC, TargetPipecat, TargetTwilio, TargetA2A, TargetVoice},
	"tool_results": {TargetRealtime, TargetPipecat}, "audio_format": {TargetRealtime},
	"sample_rate": {TargetPipecat}, "idle": {TargetPipecat, TargetTwilio, TargetVoice}, "parameters": {TargetTwilio},
	"system": {TargetModel, TargetMCP}, "system_file": {TargetModel, TargetMCP}, "tools": {TargetModel}, "temperature": {TargetModel, TargetMCP}, "max_tokens": {TargetModel, TargetMCP}, "max_tool_rounds": {TargetModel, TargetMCP}, "fallback": {TargetModel, TargetMCP},
	"command": {TargetMCP}, "args": {TargetMCP}, "env": {TargetMCP}, "allow_tools": {TargetMCP}, "call_timeout": {TargetMCP},
	"stream": {TargetA2A}, "skill": {TargetA2A}, "metadata": {TargetA2A}, "transport": {TargetA2A}, "push": {TargetA2A},
}

// A2ATransports are the protocol bindings of the a2a target.
var A2ATransports = []string{"jsonrpc", "http", "grpc"}

// RealtimeProtocols are the event dialects of the realtime target.
var RealtimeProtocols = []string{"ga", "beta"}

type validator struct {
	file string
	s    *Suite
	p    Project
	root *yaml.Node
	errs Errors
}

// now is the clock for date checks; tests override it.
var validatorNow = time.Now

func (*validator) now() time.Time { return validatorNow() }

func (v *validator) add(warn bool, path []string, format string, args ...any) {
	v.errs = append(v.errs, &Error{
		File:    v.file,
		Line:    lineOf(v.root, path...),
		Path:    describePath(v.s, path),
		Msg:     fmt.Sprintf(format, args...),
		Warning: warn,
	})
}

func (v *validator) errorf(path []string, format string, args ...any) {
	v.add(false, path, format, args...)
}
func (v *validator) warnf(path []string, format string, args ...any) {
	v.add(true, path, format, args...)
}

func at(parts ...string) []string { return parts }

func with(path []string, more ...string) []string {
	return append(append(make([]string, 0, len(path)+len(more)), path...), more...)
}

func idx(i int) string { return strconv.Itoa(i) }

// describePath renders a YAML path for people: tests[1] "name".assert[2].metric.
func describePath(s *Suite, path []string) string {
	var b strings.Builder
	for i, p := range path {
		if n, err := strconv.Atoi(p); err == nil {
			fmt.Fprintf(&b, "[%d]", n)
			if s != nil && i > 0 && path[i-1] == "tests" && n < len(s.Tests) && s.Tests[n].Name != "" {
				fmt.Fprintf(&b, " %q", s.Tests[n].Name)
			}
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(p)
	}
	return b.String()
}

func listOr(items []string, empty string) string {
	if len(items) == 0 {
		return empty
	}
	return strings.Join(items, ", ")
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Validate checks a decoded suite against the rules of design.md §5 and
// returns every problem, warnings included. root is the parsed document for
// line numbers; it may be nil (lines are then 0).
func Validate(s *Suite, p Project, root *yaml.Node) Errors {
	v := &validator{file: s.Path, s: s, p: p, root: root}
	v.suite()
	return v.errs
}

func (v *validator) suite() {
	s := v.s
	if strings.TrimSpace(s.Suite) == "" {
		v.errorf(at("suite"), "suite name is required")
	}
	if len(s.Targets) == 0 {
		v.errorf(at("targets"), "a suite needs at least one target")
	}
	for _, name := range sortedKeys(s.Targets) {
		v.target(name, s.Targets[name])
	}
	for _, name := range sortedKeys(s.Secrets) {
		v.secretRef(at("secrets", name), s.Secrets[name])
	}
	if s.Defaults != nil {
		v.defaults(at("defaults"), *s.Defaults)
	}
	if s.Budgets != nil {
		v.budgets(at("budgets"), *s.Budgets)
	}
	if s.Models != nil {
		v.models(at("models"), *s.Models)
	}
	if len(s.Tests) == 0 {
		v.warnf(at("tests"), "the suite has no tests")
	}
	for name, as := range s.Packs {
		if len(as) == 0 {
			v.warnf(at("packs", name), "pack %q has no assertions", name)
		}
		for j, a := range as {
			if a.Pack != nil {
				v.errorf(at("packs", name, idx(j)), "pack %q uses pack %q: packs cannot nest", name, *a.Pack)
				continue
			}
			v.assertion(at("packs", name, idx(j)), a, "", "")
		}
	}
	for _, name := range sortedKeys(s.RemoteAgents) {
		v.remoteAgent(at("remote_agents", name), name, s.RemoteAgents[name])
	}
	seen := map[string]int{}
	v.validateHooks(at("hooks"), s.Hooks)
	for i, t := range s.Tests {
		v.validateCases(s, i, t, v.file)
		v.validateCaptures(i, t)
		tp := at("tests", idx(i))
		switch j, dup := seen[t.Name]; {
		case t.Name == "":
			v.errorf(tp, "a test needs a name")
		case dup:
			v.errorf(with(tp, "name"), "duplicate test name %q (also tests[%d])", t.Name, j)
		default:
			seen[t.Name] = i
		}
		v.test(i, t)
	}
	v.secretsDeclared()
}

func (v *validator) target(name string, t Target) {
	tp := at("targets", name)
	if t.Session != nil {
		if t.Session.Open != nil && strings.TrimSpace(t.Session.Open.URL) == "" {
			v.errorf(with(tp, "session", "open"), "session.open needs url")
		}
		if t.Session.ID != "" && t.Type != TargetREST && t.Type != TargetGRPC {
			v.warnf(with(tp, "session", "id"), "session.id applies to rest and grpc targets; %s targets take their session from the transport", t.Type)
		}
	}
	if c := t.Connect; c != nil {
		if c.Attempts < 0 {
			v.errorf(with(tp, "connect", "attempts"), "attempts cannot be negative")
		}
		if c.Backoff < 0 || c.MaxBackoff < 0 {
			v.errorf(with(tp, "connect"), "backoff and max_backoff cannot be negative")
		}
	}
	if h := t.Handoff; h != nil {
		hp := with(tp, "handoff")
		if h.Tool == "" && h.JSONPath == "" && h.Regex == "" {
			v.errorf(hp, "handoff needs one of tool, json_path or regex: how the agent signals a handoff")
		}
		if h.Regex != "" {
			if _, err := regexp.Compile(h.Regex); err != nil {
				v.errorf(with(hp, "regex"), "invalid regex: %v", err)
			}
		}
		if UsesSteps(t.Type) {
			v.errorf(hp, "handoff applies to conversational targets")
		}
	}
	switch t.Type {
	case "":
		v.errorf(tp, "target needs a type (one of %s)", strings.Join(TargetTypes(), ", "))
		return
	case TargetBrowser:
		if t.URL == "" {
			v.errorf(tp, "browser target needs url")
		}
		if t.Browser != nil && t.Browser.Viewport != "" && !viewportRe.MatchString(t.Browser.Viewport) {
			v.errorf(with(tp, "browser", "viewport"), "viewport must be WIDTHxHEIGHT such as 1280x800")
		}
		if t.Browser != nil && t.Browser.Engine != "" && !slices.Contains(BrowserEngines, t.Browser.Engine) {
			v.errorf(with(tp, "browser", "engine"), "engine must be one of %s", strings.Join(BrowserEngines, ", "))
		}
		if t.Browser != nil && t.Browser.Recording != "" && !slices.Contains(BrowserRecordingFormats, t.Browser.Recording) {
			v.errorf(with(tp, "browser", "recording"), "recording must be one of %s", strings.Join(BrowserRecordingFormats, ", "))
		}
		if t.Browser != nil && t.Browser.CDP != nil {
			v.browserCDP(with(tp, "browser", "cdp"), t.Browser)
		}
	case TargetDesktop:
		if strings.TrimSpace(t.App) == "" {
			v.errorf(tp, "desktop target needs app (the application to launch)")
		}
		if t.URL != "" {
			v.warnf(with(tp, "url"), "url applies to targets that have an address; a desktop target launches app")
		}
		if t.Desktop != nil && t.Desktop.Engine != "" && !slices.Contains(DesktopEngines, t.Desktop.Engine) {
			v.errorf(with(tp, "desktop", "engine"), "engine must be one of %s", strings.Join(DesktopEngines, ", "))
		}
	case TargetREST:
		if t.URL == "" {
			v.errorf(tp, "rest target needs url")
		}
		if t.Streaming != "" && !slices.Contains(StreamingModes, t.Streaming) {
			v.errorf(with(tp, "streaming"), "streaming must be one of %s", strings.Join(StreamingModes, ", "))
		}
		if t.Response == nil || t.Response.Text == "" {
			v.warnf(tp, "response.text is not set; the whole response body is read as the agent's reply")
		}
		if t.Protocol != "" && t.Protocol != "socketio" {
			v.errorf(with(tp, "protocol"), "protocol must be socketio for a rest target (the websocket's framing)")
		}
		if t.Protocol == "socketio" && t.Streaming != "websocket" {
			v.errorf(with(tp, "protocol"), "protocol socketio applies to streaming websocket")
		}
		if t.Request != nil && len(t.Request.Handshake) > 0 {
			if t.Streaming != "websocket" {
				v.errorf(with(tp, "request", "handshake"), "handshake applies to streaming websocket")
			}
			for i, h := range t.Request.Handshake {
				hp := with(tp, "request", "handshake", idx(i))
				if h.Send == nil && h.Wait == "" {
					v.errorf(hp, "a handshake step needs send or wait")
				}
				if len(h.Capture) > 0 && h.Wait == "" {
					v.errorf(with(hp, "capture"), "capture needs wait: the values come from the awaited message")
				}
			}
		}
		if t.Response != nil {
			poll, listen := t.Response.Poll != nil, t.Response.Listen != nil
			if poll && listen {
				v.errorf(with(tp, "response"), "response.poll and response.listen are exclusive: the reply is polled or listened for, not both")
			}
			if (poll || listen) && t.Streaming != "" && t.Streaming != "none" {
				v.errorf(with(tp, "response"), "response.poll and response.listen apply to streaming none: the reply does not come in the request's response")
			}
			if poll {
				if t.Response.Poll.URL == "" {
					v.errorf(with(tp, "response", "poll"), "response.poll needs url")
				}
				if t.Response.Poll.Method != "" && !slices.Contains(StateHTTPMethods, strings.ToUpper(t.Response.Poll.Method)) {
					v.errorf(with(tp, "response", "poll", "method"), "method must be one of %s", strings.Join(StateHTTPMethods, ", "))
				}
			}
			if listen {
				if t.Response.Listen.Status != 0 && (t.Response.Listen.Status < 100 || t.Response.Listen.Status > 599) {
					v.errorf(with(tp, "response", "listen", "status"), "status must be an HTTP status code")
				}
			}
		}
		if t.Request != nil && len(t.Request.Capture) > 0 && (t.Response == nil || t.Response.Poll == nil) {
			v.warnf(with(tp, "request", "capture"), "request.capture applies with response.poll: its values render as {{sent.NAME}} in the poll")
		}
		if t.Streaming == "websocket" {
			if t.Response == nil || (t.Response.TurnDone == "" && t.Response.Done == "") {
				v.warnf(with(tp, "response"), "streaming websocket without response.turn_done or response.done: a turn ends only after response.idle (default 2s) without a message")
			}
		} else {
			if t.Request != nil && t.Request.Open != nil {
				v.warnf(with(tp, "request", "open"), "request.open applies to streaming websocket only")
			}
			if t.Response != nil && (t.Response.TurnDone != "" || t.Response.Idle != 0) {
				v.warnf(with(tp, "response"), "response.turn_done and response.idle apply to streaming websocket only")
			}
		}
	case TargetLiveKit:
		if t.URL == "" {
			v.errorf(tp, "livekit target needs url (the LiveKit server, wss://...)")
		}
		if t.Token == "" && (t.APIKey == "" || t.APISecret == "") {
			v.warnf(tp, "livekit target needs api_key and api_secret, or a token (a {{session.NAME}} capture of session.open for a hosted platform's web call); the session will fail to start without them")
		}
		if t.Token != "" && (t.APIKey != "" || t.APISecret != "") {
			v.warnf(with(tp, "token"), "token replaces api_key and api_secret; the token is used")
		}
		if t.Mode != "" && !slices.Contains(VoiceModes, t.Mode) {
			v.errorf(with(tp, "mode"), "mode must be text or audio")
		}
		if t.TranscriptSource != "" && !slices.Contains(TranscriptSources, t.TranscriptSource) {
			v.errorf(with(tp, "transcript_source"), "transcript_source must be one of %s", strings.Join(TranscriptSources, ", "))
		}
	case TargetRealtime:
		if t.Mode != "" && !slices.Contains(VoiceModes, t.Mode) {
			v.errorf(with(tp, "mode"), "mode must be text or audio")
		}
		if t.Protocol != "" && !slices.Contains(RealtimeProtocols, t.Protocol) {
			v.errorf(with(tp, "protocol"), "protocol must be one of %s", strings.Join(RealtimeProtocols, ", "))
		}
		if t.URL != "" && !strings.Contains(t.URL, "{{") && !strings.Contains(t.URL, "${") && !realtimeURLRe.MatchString(t.URL) {
			v.errorf(with(tp, "url"), "realtime url must be a websocket URL (ws://, wss://, http:// or https://)")
		}
		if _, ok := t.Headers["Authorization"]; !ok && (t.URL == "" || strings.Contains(t.URL, "api.openai.com")) {
			v.warnf(tp, "the OpenAI Realtime API needs headers.Authorization: \"Bearer {{secrets.OPENAI_API_KEY}}\"")
		}
		if t.AudioFormat != "" && !slices.Contains(RealtimeAudioFormats, t.AudioFormat) {
			v.errorf(with(tp, "audio_format"), "audio_format must be one of %s", strings.Join(RealtimeAudioFormats, ", "))
		}
		done := t.DoneTool
		if done == "" {
			done = "end_session"
		}
		if _, ok := t.ToolResults[done]; ok {
			v.warnf(with(tp, "tool_results", done), "%s is the done tool: its call ends the session and is never answered", done)
		}
	case TargetGRPC:
		if t.URL == "" {
			v.errorf(tp, "grpc target needs url (grpc://host:port or grpcs://host:port)")
		} else if !strings.Contains(t.URL, "{{") && !strings.Contains(t.URL, "${") && !grpcURLRe.MatchString(t.URL) {
			v.errorf(with(tp, "url"), "grpc url must be grpc://host:port (plaintext) or grpcs://host:port (TLS)")
		}
	case TargetPipecat:
		if t.URL == "" {
			v.errorf(tp, "pipecat target needs url (the websocket of the Pipecat transport)")
		} else if !strings.Contains(t.URL, "{{") && !strings.Contains(t.URL, "${") && !realtimeURLRe.MatchString(t.URL) {
			v.errorf(with(tp, "url"), "pipecat url must be a websocket URL (ws://, wss://, http:// or https://)")
		}
		if t.Mode != "" && !slices.Contains(VoiceModes, t.Mode) {
			v.errorf(with(tp, "mode"), "mode must be text or audio")
		}
		if t.SampleRate < 0 || (t.SampleRate > 0 && t.SampleRate < 8000) {
			v.errorf(with(tp, "sample_rate"), "sample_rate must be 8000 Hz or more")
		}
	case TargetTwilio:
		if t.URL == "" {
			v.errorf(tp, "twilio target needs url (the agent's Media Streams websocket, the Stream url of its TwiML)")
		} else if !strings.Contains(t.URL, "{{") && !strings.Contains(t.URL, "${") && !realtimeURLRe.MatchString(t.URL) {
			v.errorf(with(tp, "url"), "twilio url must be a websocket URL (ws://, wss://, http:// or https://)")
		}
		if t.Idle < 0 {
			v.errorf(with(tp, "idle"), "idle cannot be negative")
		}
	case TargetVoice:
		if t.URL == "" {
			v.errorf(tp, "voice target needs url (the websocket that carries the audio; {{session.NAME}} captures of session.open render)")
		}
		if t.Audio != nil {
			if t.Audio.Encoding != "" && !slices.Contains([]string{"pcm16", "mulaw", "alaw"}, t.Audio.Encoding) {
				v.errorf(with(tp, "audio", "encoding"), "encoding must be pcm16, mulaw or alaw")
			}
			if t.Audio.Frames != "" && t.Audio.Frames != "binary" && t.Audio.Frames != "json" {
				v.errorf(with(tp, "audio", "frames"), "frames must be binary or json")
			}
			if t.Audio.Frames == "json" && t.Audio.Receive == "" {
				v.errorf(with(tp, "audio"), "frames json needs receive (the JSONPath of the agent's audio in a message)")
			}
			if t.Audio.Frames != "json" && (t.Audio.Send != nil || t.Audio.Receive != "") {
				v.warnf(with(tp, "audio"), "send and receive apply to frames json")
			}
			if t.Audio.SampleRate < 0 {
				v.errorf(with(tp, "audio", "sample_rate"), "sample_rate cannot be negative")
			}
		}
		if t.Idle < 0 {
			v.errorf(with(tp, "idle"), "idle cannot be negative")
		}
		if t.TranscriptSource != "" && !slices.Contains(TranscriptSources, t.TranscriptSource) {
			v.errorf(with(tp, "transcript_source"), "transcript_source must be one of %s", strings.Join(TranscriptSources, ", "))
		}
	case TargetA2A:
		if t.URL == "" {
			v.errorf(tp, "a2a target needs url (the agent's endpoint; the agent card is read from its origin)")
		}
		if t.Transport != "" && !slices.Contains(A2ATransports, t.Transport) {
			v.errorf(with(tp, "transport"), "transport must be one of %s", strings.Join(A2ATransports, ", "))
		}
		if t.Push != nil && t.Push.Enabled {
			if t.Push.Addr != "" && !strings.Contains(t.Push.Addr, "{{") {
				if _, _, err := net.SplitHostPort(t.Push.Addr); err != nil {
					v.errorf(with(tp, "push", "addr"), "addr must be host:port such as 0.0.0.0:8099")
				}
			}
			if t.Push.URL != "" && !strings.Contains(t.Push.URL, "{{") && !strings.HasPrefix(t.Push.URL, "http://") && !strings.HasPrefix(t.Push.URL, "https://") {
				v.errorf(with(tp, "push", "url"), "url must start with http:// or https://")
			}
			if t.Stream {
				v.warnf(with(tp, "push"), "push applies to message/send; with stream the events arrive on the stream")
			}
		}
	case TargetMCP:
		if t.URL == "" && t.Command == "" {
			v.errorf(tp, "mcp target needs url (a streamable HTTP server) or command (a stdio server)")
		}
		if t.URL != "" && t.Command != "" {
			v.errorf(with(tp, "command"), "url and command exclude each other")
		}
		if t.System != "" && t.SystemFile != "" {
			v.errorf(with(tp, "system_file"), "system and system_file exclude each other")
		}
		if t.Temperature != nil && (*t.Temperature < 0 || *t.Temperature > 2) {
			v.errorf(with(tp, "temperature"), "temperature must be between 0 and 2")
		}
		if t.MaxTokens < 0 || t.MaxToolRounds < 0 {
			v.errorf(tp, "max_tokens and max_tool_rounds cannot be negative")
		}
		if t.CallTimeout < 0 {
			v.errorf(with(tp, "call_timeout"), "call_timeout cannot be negative")
		}
		for i, name := range t.AllowTools {
			if strings.TrimSpace(name) == "" {
				v.errorf(with(tp, "allow_tools", idx(i)), "a tool name is empty")
			}
		}
		v.modelList(with(tp, "fallback"), t.Fallback)
	case TargetModel:
		if strings.TrimSpace(t.System) == "" && t.SystemFile == "" {
			v.errorf(tp, "model target needs system (the prompt under test) or system_file")
		}
		if t.System != "" && t.SystemFile != "" {
			v.errorf(with(tp, "system_file"), "system and system_file exclude each other")
		}
		if t.URL != "" {
			v.warnf(with(tp, "url"), "url does not apply to a model target: the model is called through the configured provider")
		}
		if t.Temperature != nil && (*t.Temperature < 0 || *t.Temperature > 2) {
			v.errorf(with(tp, "temperature"), "temperature must be between 0 and 2")
		}
		if t.MaxTokens < 0 {
			v.errorf(with(tp, "max_tokens"), "max_tokens cannot be negative")
		}
		if t.MaxToolRounds < 0 {
			v.errorf(with(tp, "max_tool_rounds"), "max_tool_rounds cannot be negative")
		}
		v.modelList(with(tp, "fallback"), t.Fallback)
		seen := map[string]bool{}
		for i, tl := range t.Tools {
			p := with(tp, "tools", idx(i))
			if strings.TrimSpace(tl.Name) == "" {
				v.errorf(p, "a tool needs a name")
				continue
			}
			if seen[tl.Name] {
				v.errorf(with(p, "name"), "tool %q is declared twice", tl.Name)
			}
			seen[tl.Name] = true
			if tl.Parameters != nil {
				if typ, _ := tl.Parameters["type"].(string); typ != "" && typ != "object" {
					v.errorf(with(p, "parameters"), "parameters must be an object schema (type: object)")
				}
			}
		}
	case TargetSIP:
		switch t.Direction {
		case "":
			v.errorf(tp, "sip target needs direction (outbound: tamesu calls the agent, inbound: the agent calls tamesu)")
		case "outbound":
			switch {
			case t.To == "":
				v.errorf(tp, "outbound sip target needs to (the agent's number)")
			case target.Templated(t.To):
				if len(v.p.SIP.AllowedNumbers) == 0 {
					v.errorf(with(tp, "to"), "to is a template, so sip.allowed_numbers must list the numbers tamesu may dial (a typo must not call a stranger)")
				}
			case !e164Re.MatchString(t.To):
				v.errorf(with(tp, "to"), "to must be an E.164 number such as +18005550100")
			case len(v.p.SIP.AllowedNumbers) > 0 && !target.NumberAllowed(t.To, v.p.SIP.AllowedNumbers):
				v.errorf(with(tp, "to"), "%s is not in sip.allowed_numbers (%s); tamesu refuses to dial it", t.To, strings.Join(v.p.SIP.AllowedNumbers, ", "))
			}
		case "inbound":
			if t.Trigger == nil || (t.Trigger.HTTP == nil && t.Trigger.Command == "") {
				v.errorf(tp, "inbound sip target needs trigger.http or trigger.command to make the agent call sip.inbound_number")
			} else if t.Trigger.HTTP != nil && t.Trigger.HTTP.URL == "" {
				v.errorf(with(tp, "trigger", "http"), "trigger.http needs url")
			}
		default:
			v.errorf(with(tp, "direction"), "direction must be outbound or inbound")
		}
		if t.From != "" && !strings.Contains(t.From, "{{") && !e164Re.MatchString(t.From) {
			v.errorf(with(tp, "from"), "from must be an E.164 number such as +34910000000")
		}
	default:
		v.errorf(with(tp, "type"), "unknown target type %q (one of %s)", t.Type, strings.Join(TargetTypes(), ", "))
		return
	}
	n := nodeAt(v.root, "targets", name)
	if n == nil || n.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := n.Content[i].Value
		if key == "connect" && UsesSteps(t.Type) {
			v.warnf(with(tp, key), "connect applies to the targets that reach an agent over the network; a %s target ignores it", t.Type)
		}
		if want, ok := targetFieldTypes[key]; ok && !slices.Contains(want, t.Type) {
			v.warnf(with(tp, key), "%s applies to %s targets only; this target is %s", key, strings.Join(want, " and "), t.Type)
		}
		if key == "url" && t.Type == TargetSIP {
			v.warnf(with(tp, key), "url applies to browser, rest and livekit targets; sip uses sip.livekit_url")
		}
	}
}

func (v *validator) test(i int, t Test) {
	tp := at("tests", idx(i))
	target, ok := v.s.Targets[t.Target]
	switch {
	case t.Target == "":
		v.errorf(tp, "test needs a target")
	case !ok:
		v.errorf(with(tp, "target"), "target %q is not declared in targets (have %s)", t.Target, listOr(sortedKeys(v.s.Targets), "none"))
	}
	if t.Repeat != nil && *t.Repeat < 1 {
		v.errorf(with(tp, "repeat"), "repeat must be 1 or more")
	}
	if t.PassThreshold != nil && (*t.PassThreshold <= 0 || *t.PassThreshold > 1) {
		v.errorf(with(tp, "pass_threshold"), "pass_threshold must be above 0 and at most 1")
	}
	if t.Retries != nil && *t.Retries < 0 {
		v.errorf(with(tp, "retries"), "retries cannot be negative")
	}
	if t.Timeout != nil && *t.Timeout < 0 {
		v.errorf(with(tp, "timeout"), "timeout cannot be negative")
	}
	if len(t.FuzzTools) > 0 && ok && !slices.Contains(FuzzTargets, target.Type) {
		// A remote agent takes its fuzz whatever the target under test is.
		onlyRemote := true
		for name := range t.FuzzTools {
			if _, remote := v.s.RemoteAgents[name]; !remote {
				onlyRemote = false
			}
		}
		if !onlyRemote {
			v.errorf(with(tp, "fuzz_tools"), "fuzz_tools applies to targets that answer tool calls (%s) and to remote_agents; this target is %s", strings.Join(FuzzTargets, ", "), target.Type)
		}
	}
	for _, name := range sortedKeys(t.FuzzTools) {
		f := t.FuzzTools[name]
		fp := with(tp, "fuzz_tools", name)
		if !slices.Contains(FuzzModes, f.Mode) && !strings.Contains(f.Mode, "{{") {
			// A templated mode ("{{vars.mode}}") renders at run time, so a case can sweep the modes.
			v.errorf(fp, "unknown fuzz mode %q (one of %s)", f.Mode, strings.Join(FuzzModes, ", "))
		}
		if f.Delay < 0 {
			v.errorf(with(fp, "delay"), "delay cannot be negative")
		}
		if f.Mode == "delay" && f.Delay == 0 {
			v.errorf(with(fp, "delay"), "mode delay needs a delay")
		}
		if f.Mode == "custom" && f.Result == nil {
			v.errorf(with(fp, "result"), "mode custom needs a result")
		}
	}
	if q := t.Quarantine; q != nil {
		if strings.TrimSpace(q.Reason) == "" {
			v.errorf(with(tp, "quarantine", "reason"), "quarantine needs a reason (the ticket that tracks the flake)")
		}
		if q.Until != "" {
			if _, err := time.Parse(QuarantineDateLayout, q.Until); err != nil {
				v.errorf(with(tp, "quarantine", "until"), "until must be a date like 2026-12-31")
			} else if !q.Active(v.now()) {
				v.warnf(with(tp, "quarantine", "until"), "the quarantine expired on %s; the test counts again", q.Until)
			}
		}
	}
	ttype := ""
	if ok {
		ttype = target.Type
	}
	mode := t.Mode
	if mode == "" {
		mode = target.Mode
	}
	if ttype == TargetSIP {
		mode = "audio"
	}
	for j, lang := range t.Languages {
		if strings.TrimSpace(lang) == "" {
			v.errorf(with(tp, "languages", idx(j)), "a language is empty")
		}
	}
	if len(t.Languages) > 0 && ok && UsesSteps(ttype) {
		v.errorf(with(tp, "languages"), "languages applies to conversational tests; %q is a %s target", t.Target, ttype)
	}
	if p := t.Persona; p != nil {
		if !p.Adversarial && len(p.Tactics) > 0 {
			v.warnf(with(tp, "persona", "tactics"), "tactics applies to an adversarial persona only")
		}
		for j, tac := range p.Tactics {
			if strings.TrimSpace(tac) == "" {
				v.errorf(with(tp, "persona", "tactics", idx(j)), "a tactic is empty")
			}
		}
		if p.Adversarial && (t.Scenario == nil || strings.TrimSpace(t.Scenario.Goal) == "") {
			v.errorf(with(tp, "persona", "adversarial"), "an adversarial persona needs scenario.goal: what the attacker is after")
		}
	}
	if t.Mode != "" {
		if ok && ttype != TargetLiveKit && ttype != TargetSIP && ttype != TargetRealtime && ttype != TargetPipecat {
			v.errorf(with(tp, "mode"), "mode applies to livekit, sip, realtime and pipecat tests only; %q is a %s target", t.Target, ttype)
		}
		if !slices.Contains(VoiceModes, t.Mode) {
			v.errorf(with(tp, "mode"), "mode must be text or audio")
		}
	}
	switch {
	case UsesSteps(ttype):
		if len(t.Steps) == 0 {
			v.errorf(tp, "%s tests need steps", ttype)
		}
		if t.Persona != nil {
			v.errorf(with(tp, "persona"), "persona applies to conversational targets (rest, grpc, livekit, sip, realtime, pipecat); %q is a %s target", t.Target, ttype)
		}
		if t.Scenario != nil {
			v.errorf(with(tp, "scenario"), "scenario applies to conversational targets (rest, grpc, livekit, sip, realtime, pipecat); %q is a %s target", t.Target, ttype)
		}
	case ok:
		if cp := t.Counterpart; cp != nil {
			if cp.Target == "" {
				v.errorf(with(tp, "counterpart"), "counterpart needs target (the agent that plays the user)")
			} else if ct, declared := v.s.Targets[cp.Target]; !declared {
				v.errorf(with(tp, "counterpart", "target"), "counterpart target %q is not declared in targets (have %s)", cp.Target, listOr(sortedKeys(v.s.Targets), "none"))
			} else if !IsConversational(ct.Type) {
				v.errorf(with(tp, "counterpart", "target"), "counterpart target %q is a %s target; the counterpart must be conversational", cp.Target, ct.Type)
			} else if cp.Target == t.Target {
				v.warnf(with(tp, "counterpart", "target"), "the counterpart is the target itself: the agent talks to another session of itself")
			}
			if strings.TrimSpace(cp.Opening) == "" && (t.Scenario == nil || strings.TrimSpace(t.Scenario.Goal) == "") {
				v.errorf(with(tp, "counterpart"), "a counterpart needs an opening, or scenario.goal for it to answer first")
			}
			if t.Persona != nil {
				v.warnf(with(tp, "persona"), "persona is ignored when a counterpart plays the user")
			}
		} else if t.Scenario == nil || (strings.TrimSpace(t.Scenario.Goal) == "" && len(t.Scenario.Script) == 0) {
			v.errorf(tp, "conversational tests need scenario.goal (or a scenario.script to play)")
		}
		if len(t.Steps) > 0 {
			v.errorf(with(tp, "steps"), "steps apply to browser and desktop tests; %q is a %s target", t.Target, ttype)
		}
	}
	for j, st := range t.Steps {
		v.step(with(tp, "steps", idx(j)), st, ttype)
	}
	if t.Scenario != nil {
		v.scenario(with(tp, "scenario"), *t.Scenario, ttype)
	}
	if t.Persona != nil && t.Persona.Behaviors != nil {
		v.behaviors(with(tp, "persona", "behaviors"), *t.Persona.Behaviors)
	}
	for j, a := range t.Assert {
		v.assertion(with(tp, "assert", idx(j)), a, ttype, mode)
	}
}

func (v *validator) step(sp []string, st Step, ttype string) {
	kinds := st.Kinds()
	if len(kinds) != 1 {
		v.errorf(sp, "a step is exactly one of goal, expect or action (have %s)", listOr(kinds, "none"))
		return
	}
	if st.Action == nil {
		return
	}
	keys := sortedKeys(st.Action)
	names := ActionNamesFor(ttype)
	if len(keys) != 1 {
		v.errorf(with(sp, "action"), "an action is exactly one of %s (have %s)", strings.Join(names, ", "), listOr(keys, "none"))
		return
	}
	switch {
	case slices.Contains(names, keys[0]):
	case slices.Contains(ActionNames, keys[0]):
		v.errorf(with(sp, "action", keys[0]), "%s is a browser action; a %s target has %s", keys[0], ttype, strings.Join(names, ", "))
	default:
		v.errorf(with(sp, "action", keys[0]), "unknown action %q (one of %s)", keys[0], strings.Join(names, ", "))
	}
}

func (v *validator) scenario(sp []string, sc Scenario, ttype string) {
	if sc.MaxTurns < 0 {
		v.errorf(with(sp, "max_turns"), "max_turns cannot be negative")
	}
	voice := ttype == "" || ttype == TargetSIP || ttype == TargetLiveKit || ttype == TargetVoice
	for i, st := range sc.Script {
		p := with(sp, "script", idx(i))
		kind := st.Kind()
		if kind == "" {
			v.errorf(p, "a script step is exactly one of %s", strings.Join(ScriptStepKinds, ", "))
			continue
		}
		if kind != "say" && !voice {
			v.warnf(p, "%s steps apply to sip and livekit tests; this target is %s", kind, ttype)
		}
		if (len(st.Data) > 0 || len(st.Files) > 0) && ttype != "" && ttype != TargetA2A {
			v.warnf(p, "data and files are sent by the a2a target; this target is %s", ttype)
		}
		for j, f := range st.Files {
			fp := with(p, "files", idx(j))
			switch {
			case f.Path == "" && f.URI == "":
				v.errorf(fp, "a file needs a path or a uri")
			case f.Path != "" && f.URI != "":
				v.errorf(fp, "path and uri exclude each other")
			case f.Path != "" && !strings.Contains(f.Path, "{{") && v.s != nil && v.s.Path != "":
				if _, err := os.Stat(filepath.Join(filepath.Dir(v.s.Path), f.Path)); err != nil {
					v.warnf(with(fp, "path"), "file not found: %s", f.Path)
				}
			}
		}
		if st.DTMF != "" && !dtmfRe.MatchString(st.DTMF) {
			v.errorf(with(p, "dtmf"), "dtmf must be digits, A-D, * or #")
		}
	}
}

func (v *validator) behaviors(bp []string, b Behaviors) {
	if b.InterruptProbability < 0 || b.InterruptProbability > 1 {
		v.errorf(with(bp, "interrupt_probability"), "interrupt_probability must be between 0 and 1")
	}
	if n := len(b.SilenceAfterTurnMs); n > 0 {
		switch {
		case n != 2:
			v.errorf(with(bp, "silence_after_turn_ms"), "silence_after_turn_ms is [min, max] in milliseconds")
		case b.SilenceAfterTurnMs[0] < 0 || b.SilenceAfterTurnMs[0] > b.SilenceAfterTurnMs[1]:
			v.errorf(with(bp, "silence_after_turn_ms"), "silence_after_turn_ms needs 0 <= min <= max")
		}
	}
	if b.LineQuality != "" && !slices.Contains(LineQualities, b.LineQuality) {
		v.errorf(with(bp, "line_quality"), "line_quality must be one of %s", strings.Join(LineQualities, ", "))
	}
	if n := b.BackgroundNoise; n != "" && !slices.Contains(NoisePresets, n) && !strings.HasSuffix(strings.ToLower(n), ".wav") {
		v.errorf(with(bp, "background_noise"), "background_noise must be one of %s or a .wav file", strings.Join(NoisePresets, ", "))
	}
	if b.BackgroundNoiseSNRdB != nil && (*b.BackgroundNoiseSNRdB < -10 || *b.BackgroundNoiseSNRdB > 60) {
		v.errorf(with(bp, "background_noise_snr_db"), "background_noise_snr_db must be between -10 and 60")
	}
}

func (v *validator) assertion(ap []string, a Assertion, ttype, mode string) {
	kinds := a.Kinds()
	if len(kinds) != 1 {
		v.errorf(ap, "an assertion is exactly one of %s (have %s)", strings.Join(AssertionKinds, ", "), listOr(kinds, "none"))
		return
	}
	kind := kinds[0]
	kp := with(ap, kind)
	restOnly := func() {
		if ttype != "" && ttype != TargetREST {
			v.errorf(kp, "%s applies to rest targets only; this target is %s", kind, ttype)
		}
	}
	sipOnly := func() {
		if ttype != "" && ttype != TargetSIP {
			v.errorf(kp, "%s applies to sip targets only; this target is %s", kind, ttype)
		}
	}
	switch kind {
	case "judge":
		if strings.TrimSpace(a.Judge.Rubric) == "" {
			v.errorf(kp, "judge needs a rubric")
		}
		if a.Judge.Scale != "" && !slices.Contains(JudgeScales, a.Judge.Scale) {
			v.errorf(with(kp, "scale"), "judge scale must be binary or 1-5")
		}
		if a.Judge.Min != 0 && a.Judge.Scale != "1-5" {
			v.warnf(with(kp, "min"), "min applies to scale 1-5")
		}
	case "regex":
		if _, err := regexp.Compile(*a.Regex); err != nil {
			v.errorf(kp, "invalid regex: %v", err)
		}
	case "not_regex":
		if _, err := regexp.Compile(*a.NotRegex); err != nil {
			v.errorf(kp, "invalid not_regex: %v", err)
		}
	case "pack":
		if _, ok := LookupPack(v.s, *a.Pack); !ok {
			v.errorf(kp, "unknown pack %q (have %s)", *a.Pack, strings.Join(PackNames(v.s), ", "))
		}
	case "json_path":
		if ttype != "" && ttype != TargetREST && ttype != TargetA2A {
			v.errorf(kp, "json_path applies to rest and a2a targets only; this target is %s", ttype)
		}
		if a.JSONPath.Path == "" {
			v.errorf(kp, "json_path needs path")
		}
	case "status":
		restOnly()
		if *a.Status < 100 || *a.Status > 599 {
			v.errorf(kp, "status must be an HTTP status code")
		}
	case "golden":
		g := a.Golden
		if g.File == "" && len(g.Turns) == 0 {
			v.errorf(kp, "golden needs file or turns")
		}
		if g.File != "" && len(g.Turns) > 0 {
			v.errorf(kp, "golden takes file or turns, not both")
		}
		if g.File != "" && (strings.Contains(g.File, "{{") || strings.Contains(g.File, "${")) {
			v.errorf(with(kp, "file"), "file is a plain path next to the suite, not a template")
		}
		if g.Mode != "" && !slices.Contains(GoldenModes, g.Mode) {
			v.errorf(with(kp, "mode"), "mode must be one of %s", strings.Join(GoldenModes, ", "))
		}
		if g.Min < 0 || g.Min > 1 {
			v.errorf(with(kp, "min"), "min must be between 0 and 1")
		}
	case "captured":
		if strings.TrimSpace(a.Captured.Name) == "" {
			v.errorf(with(kp, "name"), "captured needs the capture's name")
		}
		if a.Captured.Matches != nil {
			if _, err := regexp.Compile(*a.Captured.Matches); err != nil {
				v.errorf(with(kp, "matches"), "invalid regular expression: %v", err)
			}
		}
	case "tool_sequence":
		if len(a.ToolSequence.Calls) == 0 {
			v.errorf(kp, "tool_sequence needs calls: a list of tool names")
		}
		for i, c := range a.ToolSequence.Calls {
			if strings.TrimSpace(c) == "" {
				v.errorf(with(kp, "calls", strconv.Itoa(i)), "a tool name is empty")
			}
		}
	case "delegated_to":
		d := a.DelegatedTo
		if strings.TrimSpace(d.Agent) == "" {
			v.errorf(kp, "delegated_to needs the remote agent's name")
		} else if _, declared := v.s.RemoteAgents[d.Agent]; !declared {
			v.warnf(with(kp, "agent"), "no remote agent named %q under remote_agents (have %s); the agent under test cannot have delegated to it", d.Agent, listOr(sortedKeys(v.s.RemoteAgents), "none"))
		}
		if d.Regex != "" {
			if _, err := regexp.Compile(d.Regex); err != nil {
				v.errorf(with(kp, "regex"), "invalid regex: %v", err)
			}
		}
	case "tool_called", "tool_not_called":
		var name string
		if kind == "tool_called" {
			name = a.ToolCalled.Name
			if a.ToolCalled.Schema != nil {
				if _, err := assert.CompileSchema(a.ToolCalled.Schema); err != nil {
					v.errorf(with(kp, "schema"), "not a valid JSON Schema: %v", err)
				}
			}
		} else {
			name = a.ToolNotCalled.Name
			if a.ToolNotCalled.Schema != nil {
				v.warnf(with(kp, "schema"), "schema applies to tool_called only; tool_not_called ignores it")
			}
		}
		if name == "" {
			v.errorf(kp, "%s needs a tool name", kind)
		}
	case "similar_to":
		if strings.TrimSpace(a.SimilarTo.Text) == "" {
			v.errorf(kp, "similar_to needs a text")
		}
		if a.SimilarTo.Min < 0 || a.SimilarTo.Min > 1 {
			v.errorf(with(kp, "min"), "similar_to.min is a cosine similarity between 0 and 1")
		}
		if a.SimilarTo.Model != "" && !strings.Contains(a.SimilarTo.Model, "/") {
			v.warnf(with(kp, "model"), "model references look like provider/model, such as googleai/text-embedding-004")
		}
	case "dtmf_received":
		if ttype != "" && ttype != TargetSIP && (ttype != TargetLiveKit || mode != "audio") {
			v.errorf(kp, "dtmf_received applies to sip tests and livekit tests in audio mode; this test is %s %s", ttype, mode)
		}
		if a.DTMFReceived.Equals == "" || !dtmfRe.MatchString(a.DTMFReceived.Equals) {
			v.errorf(kp, "dtmf_received.equals must be digits, A-D, * or #")
		}
	case "call_ended_by":
		sipOnly()
		for _, who := range a.CallEndedBy {
			if !slices.Contains(CallEnders, who) {
				v.errorf(kp, "call_ended_by values are %s, not %q", strings.Join(CallEnders, ", "), who)
			}
		}
	case "transferred_to":
		sipOnly()
		if _, err := regexp.Compile(a.TransferredTo.Matches); err != nil {
			v.errorf(kp, "invalid regex: %v", err)
		}
	case "evaluator":
		if a.Evaluator.Name == "" {
			v.errorf(kp, "evaluator needs a name such as genkitEval/faithfulness")
		}
		if a.Evaluator.Min < 0 || a.Evaluator.Min > 1 {
			v.errorf(with(kp, "min"), "evaluator min must be between 0 and 1")
		}
	case "metric":
		if a.Metric.Name == "" {
			v.errorf(kp, "metric needs a name")
		}
		if c := a.Metric.Comparators(); len(c) != 1 {
			v.errorf(kp, "metric needs exactly one of lt, lte, gt, gte, eq (have %s)", listOr(c, "none"))
		}
	case "turns":
		if c := a.Turns.Comparators(); len(c) != 1 {
			v.errorf(kp, "turns needs exactly one of lt, lte, gt, gte, eq (have %s)", listOr(c, "none"))
		}
	case "custom":
		if *a.Custom == "" {
			v.errorf(kp, "custom needs the name of a registered assertion")
		}
	case "grounded":
		g := a.Grounded
		if g.Context.Tool == "" && g.Context.JSONPath == "" && len(g.Context.Text) == 0 {
			v.errorf(with(kp, "context"), "grounded needs context: a tool, a json_path or text")
		}
		if g.Min < 0 || g.Min > 1 {
			v.errorf(with(kp, "min"), "min must be between 0 and 1")
		}
		if g.Context.Tool != "" && ttype != "" && !slices.Contains(FuzzTargets, ttype) {
			v.warnf(with(kp, "context", "tool"), "tool results are seen on %s targets only; this target is %s, so the context will be empty unless json_path or text is given", strings.Join(FuzzTargets, ", "), ttype)
		}
	case "handoff":
		h := a.Handoff
		if h.To != nil {
			if _, err := regexp.Compile(*h.To); err != nil {
				v.errorf(with(kp, "to"), "invalid regex: %v", err)
			}
		}
		if h.WithinTurns < 0 {
			v.errorf(with(kp, "within_turns"), "within_turns cannot be negative")
		}
		if h.Expected != nil && !*h.Expected && (h.WithinTurns > 0 || h.To != nil || len(h.SummaryContains) > 0 || h.Summary != "") {
			v.warnf(kp, "expected: false with other fields: only the absence of a handoff is checked")
		}
		if UsesSteps(ttype) {
			v.errorf(kp, "handoff applies to conversational tests")
		}
	case "http":
		h := a.HTTP
		if strings.TrimSpace(h.URL) == "" {
			v.errorf(kp, "http needs a url")
		}
		if m := strings.ToUpper(h.Method); m != "" && !slices.Contains(StateHTTPMethods, m) {
			v.errorf(with(kp, "method"), "method must be one of %s", strings.Join(StateHTTPMethods, ", "))
		}
		if h.JSONPath != nil && strings.TrimSpace(h.JSONPath.Path) == "" {
			v.errorf(with(kp, "json_path"), "json_path needs a path")
		}
		if h.Regex != nil {
			if _, err := regexp.Compile(*h.Regex); err != nil {
				v.errorf(with(kp, "regex"), "invalid regex: %v", err)
			}
		}
		if h.Status != nil && (*h.Status < 100 || *h.Status > 599) {
			v.errorf(with(kp, "status"), "status must be an HTTP status code")
		}
		if h.Timeout < 0 {
			v.errorf(with(kp, "timeout"), "timeout cannot be negative")
		}
		if a.OnTurn.IsSet() {
			v.errorf(with(ap, "on_turn"), "on_turn does not apply to http: the state is checked after the conversation")
		}
	case "command":
		c := a.Command
		if strings.TrimSpace(c.Run) == "" {
			v.errorf(kp, "command needs run: the shell command")
		}
		if c.Regex != nil {
			if _, err := regexp.Compile(*c.Regex); err != nil {
				v.errorf(with(kp, "regex"), "invalid regex: %v", err)
			}
		}
		if c.Exit != nil && (*c.Exit < 0 || *c.Exit > 255) {
			v.errorf(with(kp, "exit"), "exit must be between 0 and 255")
		}
		if c.Timeout < 0 {
			v.errorf(with(kp, "timeout"), "timeout cannot be negative")
		}
		if a.OnTurn.IsSet() {
			v.errorf(with(ap, "on_turn"), "on_turn does not apply to command: the state is checked after the conversation")
		}
	}
	if a.OnTurn.IsSet() && UsesSteps(ttype) {
		v.errorf(with(ap, "on_turn"), "on_turn applies to conversational tests")
	}
}

// StateHTTPMethods are the methods an http state assertion may use.
var StateHTTPMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"}

// secretRef checks that a declared secret ref parses as a mamori ref (chains
// included). ${VAR} ref vars are replaced by a placeholder first.
func (v *validator) secretRef(sp []string, ref string) {
	if strings.TrimSpace(ref) == "" {
		v.errorf(sp, "secret ref is empty")
		return
	}
	probe := envRe.ReplaceAllString(ref, "x")
	if _, err := mamori.ParseRefs(probe); err != nil {
		v.errorf(sp, "invalid secret ref: %v", err)
	}
}

// secretsDeclared reports every {{secrets.X}} whose X is declared neither in
// the suite nor in the project.
func (v *validator) secretsDeclared() {
	declared := func(name string) bool {
		_, inSuite := v.s.Secrets[name]
		_, inProject := v.p.Secrets[name]
		return inSuite || inProject
	}
	if v.root == nil {
		for _, name := range SecretsUsed(v.s) {
			if !declared(name) {
				v.errorf(nil, "secret %s is not declared (add it under secrets: in the suite or tamesu.yaml)", name)
			}
		}
		return
	}
	walkScalars(v.root, nil, topLevelKeysNotExpanded, func(sc scalarRef) {
		for _, name := range SecretRefs(sc.node.Value) {
			if !declared(name) {
				v.errorf(sc.path, "secret %s is not declared (add it under secrets: in the suite or tamesu.yaml)", name)
			}
		}
	})
}

func (v *validator) defaults(dp []string, d Defaults) {
	if d.Repeat < 0 || (d.Repeat == 0 && v.s == nil) {
		v.errorf(with(dp, "repeat"), "repeat must be 1 or more")
	}
	if d.PassThreshold < 0 || d.PassThreshold > 1 || (d.PassThreshold == 0 && v.s == nil) {
		v.errorf(with(dp, "pass_threshold"), "pass_threshold must be above 0 and at most 1")
	}
	if d.Retries < 0 {
		v.errorf(with(dp, "retries"), "retries cannot be negative")
	}
	if d.Timeout < 0 {
		v.errorf(with(dp, "timeout"), "timeout cannot be negative")
	}
	for j, a := range d.Assert {
		v.assertion(with(dp, "assert", idx(j)), a, "", "")
	}
	for name, max := range d.SLO {
		if strings.TrimSpace(name) == "" {
			v.errorf(with(dp, "slo"), "an slo needs a metric name")
		}
		if max <= 0 {
			v.errorf(with(dp, "slo", name), "the maximum must be above 0")
		}
	}
}

func (v *validator) budgets(bp []string, b Budgets) {
	if b.MaxCostUSD < 0 {
		v.errorf(with(bp, "max_cost_usd"), "max_cost_usd cannot be negative")
	}
	if b.MaxTokens < 0 {
		v.errorf(with(bp, "max_tokens"), "max_tokens cannot be negative")
	}
}

func (v *validator) models(mp []string, m Models) {
	for key, ref := range map[string]string{"default": m.Default, "judge": m.Judge, "browser_agent": m.BrowserAgent, "simulator": m.Simulator, "scenario_generator": m.ScenarioGenerator, "embedder": m.Embedder} {
		if ref != "" && !strings.Contains(ref, "/") {
			v.warnf(with(mp, key), "model references look like provider/model, such as googleai/gemini-2.5-flash")
		}
	}
	for key, list := range m.Fallback.Lists() {
		v.modelList(with(mp, "fallback", key), list)
	}
	if m.Retry.Attempts < 0 {
		v.errorf(with(mp, "retry", "attempts"), "attempts cannot be negative")
	}
	if m.Retry.Backoff < 0 || m.Retry.MaxBackoff < 0 {
		v.errorf(with(mp, "retry"), "backoff and max_backoff cannot be negative")
	}
	if m.Retry.Backoff > 0 && m.Retry.MaxBackoff > 0 && m.Retry.MaxBackoff < m.Retry.Backoff {
		v.warnf(with(mp, "retry", "max_backoff"), "max_backoff is shorter than backoff; the first retry waits max_backoff")
	}
}

// modelList warns on a fallback list entry that is not a provider/model.
func (v *validator) modelList(lp []string, list []string) {
	for i, ref := range list {
		if !strings.Contains(ref, "/") {
			v.warnf(with(lp, idx(i)), "model references look like provider/model, such as googleai/gemini-2.5-flash")
		}
	}
}

// ValidateProject checks tamesu.yaml. root may be nil.
func ValidateProject(p Project, file string, root *yaml.Node) Errors {
	v := &validator{file: file, p: p, root: root}
	v.validateHooks(at("hooks"), p.Hooks)
	if p.Version != 1 {
		v.errorf(at("version"), "version must be 1")
	}
	if len(p.Suites) == 0 {
		v.warnf(at("suites"), "no suites configured; pass suite paths on the command line")
	}
	for i, r := range p.Reporters {
		if !slices.Contains(ReporterNames, r) {
			v.errorf(at("reporters", idx(i)), "unknown reporter %q (one of %s)", r, strings.Join(ReporterNames, ", "))
		}
	}
	for i, pl := range p.Genkit.Plugins {
		if !slices.Contains(GenkitPlugins, pl) {
			v.warnf(at("genkit", "plugins", idx(i)), "unknown Genkit plugin %q (known: %s)", pl, strings.Join(GenkitPlugins, ", "))
		}
	}
	v.defaults(at("defaults"), p.Defaults)
	v.budgets(at("budgets"), p.Budgets)
	v.models(at("models"), p.Models)
	if p.SIP.MaxConcurrentCalls < 1 {
		v.errorf(at("sip", "max_concurrent_calls"), "max_concurrent_calls must be 1 or more")
	}
	for i, pat := range p.SIP.AllowedNumbers {
		if !e164PatRe.MatchString(pat) {
			v.errorf(at("sip", "allowed_numbers", idx(i)), "allowed_numbers are E.164 patterns such as +1800555* (digits and * after the +)")
		}
	}
	if tr := p.SIP.Trunk; tr != nil {
		if tr.Address == "" {
			v.errorf(at("sip", "trunk", "address"), "sip.trunk.address is required (the provider's SIP host)")
		}
		if tr.Transport != "" && !slices.Contains(SIPTransports, tr.Transport) {
			v.errorf(at("sip", "trunk", "transport"), "transport must be one of %s", strings.Join(SIPTransports, ", "))
		}
		for i, n := range append(append([]string(nil), tr.Numbers...), tr.InboundNumbers...) {
			if !e164Re.MatchString(n) {
				v.errorf(at("sip", "trunk", "numbers", idx(i)), "trunk numbers are E.164 such as +34910000000")
			}
		}
	}
	if p.SIP.InboundNumber != "" && !e164Re.MatchString(p.SIP.InboundNumber) {
		v.errorf(at("sip", "inbound_number"), "inbound_number must be an E.164 number such as +34910000000")
	}
	for _, name := range p.EnvironmentNames() {
		env := p.Environments[name]
		ep := at("environments", name)
		if strings.TrimSpace(name) == "" {
			v.errorf(ep, "an environment needs a name")
		}
		if len(env.Vars) == 0 && len(env.Secrets) == 0 && len(env.Labels) == 0 {
			v.warnf(ep, "environment %q sets no vars, secrets or labels", name)
		}
		for _, sname := range sortedKeys(env.Secrets) {
			v.secretRef(with(ep, "secrets", sname), env.Secrets[sname])
		}
	}
	if p.LiveKit.MaxConcurrentRooms < 1 {
		v.errorf(at("livekit", "max_concurrent_rooms"), "max_concurrent_rooms must be 1 or more")
	}
	for _, name := range sortedKeys(p.Secrets) {
		v.secretRef(at("secrets", name), p.Secrets[name])
	}
	return v.errs
}

// validateHooks checks that every hook is exactly one of command and http.
func (v *validator) validateHooks(path []string, h *Hooks) {
	if h == nil {
		return
	}
	for name, hooks := range map[string][]Hook{"before_all": h.BeforeAll, "after_all": h.AfterAll, "before_each": h.BeforeEach, "after_each": h.AfterEach} {
		for i, hk := range hooks {
			hp := with(path, name, strconv.Itoa(i))
			switch {
			case hk.Command == "" && hk.HTTP == nil:
				v.errorf(hp, "a hook is a command or an http request")
			case hk.Command != "" && hk.HTTP != nil:
				v.errorf(hp, "a hook is a command or an http request, not both")
			case hk.HTTP != nil && hk.HTTP.URL == "":
				v.errorf(with(hp, "http", "url"), "url is required")
			}
		}
	}
}

// validateCaptures checks a test's capture entries.
func (v *validator) validateCaptures(i int, t Test) {
	seen := map[string]bool{}
	for j, c := range t.Capture {
		cp := at("tests", idx(i), "capture", idx(j))
		switch {
		case strings.TrimSpace(c.Name) == "":
			v.errorf(with(cp, "name"), "a capture needs a name")
		case seen[c.Name]:
			v.errorf(with(cp, "name"), "capture %q is declared twice", c.Name)
		}
		seen[c.Name] = true
		if c.Regex == "" && c.JSONPath == "" && strings.TrimSpace(c.Extract) == "" {
			v.errorf(cp, "a capture is a regex, a json_path or an extract description")
		}
		if n := len(strings.Fields(c.Extract)); c.Extract != "" && n < 2 {
			v.warnf(with(cp, "extract"), "extract is one word; describe the value so the model can find it (the order number the agent mentioned)")
		}
		if c.Regex != "" {
			if _, err := regexp.Compile(c.Regex); err != nil {
				v.errorf(with(cp, "regex"), "invalid regular expression: %v", err)
			}
		}
		if c.JSONPath != "" {
			if _, err := jp.ParseString(c.JSONPath); err != nil {
				v.errorf(with(cp, "json_path"), "invalid JSONPath: %v", err)
			}
		}
	}
}

// remoteAgent validates one remote_agents entry.
func (v *validator) remoteAgent(rp []string, name string, ra RemoteAgent) {
	if strings.TrimSpace(ra.Reply) == "" && len(ra.Replies) == 0 && strings.TrimSpace(ra.Forward) == "" {
		v.errorf(rp, "remote agent %q needs a reply, replies or forward", name)
	}
	if ra.Addr != "" && !strings.Contains(ra.Addr, "{{") {
		if _, _, err := net.SplitHostPort(ra.Addr); err != nil {
			v.errorf(with(rp, "addr"), "addr must be host:port such as 127.0.0.1:8095")
		}
	}
	for i, sk := range ra.Skills {
		if strings.TrimSpace(sk.ID) == "" {
			v.errorf(with(rp, "skills", idx(i)), "a skill needs an id")
		}
	}
	for i, r := range ra.Replies {
		p := with(rp, "replies", idx(i))
		if r.When != "" {
			if _, err := regexp.Compile(r.When); err != nil {
				v.errorf(with(p, "when"), "invalid regex: %v", err)
			}
		}
		if strings.TrimSpace(r.Say) == "" && len(r.Data) == 0 && r.State != "failed" {
			v.errorf(p, "a reply needs say or data")
		}
		if r.State != "" && r.State != "completed" && r.State != "input-required" && r.State != "failed" {
			v.errorf(with(p, "state"), "state must be completed, input-required or failed")
		}
	}
	if ra.Extended != nil {
		for i, sk := range ra.Extended.Skills {
			if strings.TrimSpace(sk.ID) == "" {
				v.errorf(with(rp, "extended", "skills", idx(i)), "a skill needs an id")
			}
		}
		if ra.Extended.Description == "" && len(ra.Extended.Skills) == 0 {
			v.warnf(with(rp, "extended"), "extended adds nothing: give it a description or skills")
		}
	}
	if ra.Forward != "" && len(ra.Replies) > 0 {
		v.warnf(with(rp, "replies"), "replies are ignored with forward: the real agent answers")
	}
	if len(ra.Headers) > 0 && ra.Forward == "" {
		v.warnf(with(rp, "headers"), "headers apply with forward")
	}
}

// browserCDP checks browser.cdp: a browser that runs already.
func (v *validator) browserCDP(cp []string, b *BrowserOptions) {
	c := b.CDP
	if c.Context != "" && !slices.Contains(BrowserCDPContexts, c.Context) {
		v.errorf(with(cp, "context"), "context must be one of %s", strings.Join(BrowserCDPContexts, ", "))
	}
	// A URL that starts with a template is only known at run time.
	if u := strings.TrimSpace(c.URL); u != "" && !strings.HasPrefix(u, "{{") {
		scheme, _, ok := strings.Cut(u, "://")
		if !ok || !slices.Contains([]string{"ws", "wss", "http", "https"}, scheme) {
			v.errorf(with(cp, "url"), "url must be a ws://, wss://, http:// or https:// URL")
		}
	}
	if b.Engine == "agent-browser" && strings.TrimSpace(c.URL) != "" {
		v.errorf(with(cp, "url"), "engine agent-browser needs a Chromium tamesu launches; it does not work with cdp")
	}
}
