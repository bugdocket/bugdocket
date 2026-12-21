package grouping

import "encoding/json"

// DisplayFrame is API JSON for one stack frame in the issue inspector.
type DisplayFrame struct {
	Filename    string         `json:"filename"`
	AbsPath     string         `json:"abs_path,omitempty"`
	Function    string         `json:"function,omitempty"`
	Module      string         `json:"module,omitempty"`
	Lineno      *int           `json:"lineno,omitempty"`
	Colno       *int           `json:"colno,omitempty"`
	InApp       *bool          `json:"in_app,omitempty"`
	ContextLine string         `json:"context_line,omitempty"`
	PreContext  []string       `json:"pre_context,omitempty"`
	PostContext []string       `json:"post_context,omitempty"`
	Vars        map[string]any `json:"vars,omitempty"`
}

// DisplayException is API JSON for one exception in the issue inspector, including its frames.
type DisplayException struct {
	Type    string         `json:"type"`
	Value   string         `json:"value,omitempty"`
	Module  string         `json:"module,omitempty"`
	Handled *bool          `json:"handled,omitempty"`
	Frames  []DisplayFrame `json:"frames"`
}

// DisplayRequest is API JSON for the HTTP request captured on an event.
type DisplayRequest struct {
	Method      string            `json:"method,omitempty"`
	URL         string            `json:"url,omitempty"`
	QueryString string            `json:"query_string,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
}

// DisplayUser is API JSON for the Sentry user block on an event.
type DisplayUser struct {
	ID        string `json:"id,omitempty"`
	Email     string `json:"email,omitempty"`
	Username  string `json:"username,omitempty"`
	IPAddress string `json:"ip_address,omitempty"`
}

// DisplayBreadcrumb is API JSON for one breadcrumb on an event.
type DisplayBreadcrumb struct {
	Timestamp string         `json:"timestamp,omitempty"`
	Type      string         `json:"type,omitempty"`
	Category  string         `json:"category,omitempty"`
	Level     string         `json:"level,omitempty"`
	Message   string         `json:"message,omitempty"`
	Data      map[string]any `json:"data,omitempty"`
}

// DisplayEvent is the inspector-shaped view of a stored Sentry payload. JSON-tagged; copied into store.IssueEventDetail for GET /api/issues/:id.
type DisplayEvent struct {
	EventID     string              `json:"event_id"`
	Timestamp   string              `json:"timestamp,omitempty"`
	Platform    string              `json:"platform,omitempty"`
	Logger      string              `json:"logger,omitempty"`
	ServerName  string              `json:"server_name,omitempty"`
	Transaction string              `json:"transaction,omitempty"`
	Dist        string              `json:"dist,omitempty"`
	Culprit     string              `json:"culprit,omitempty"`
	Level       string              `json:"level,omitempty"`
	Environment string              `json:"environment,omitempty"`
	Release     string              `json:"release,omitempty"`
	Message     string              `json:"message,omitempty"`
	Handled     *bool               `json:"handled,omitempty"`
	Tags        map[string]string   `json:"tags"`
	Exceptions  []DisplayException  `json:"exceptions"`
	Request     *DisplayRequest     `json:"request,omitempty"`
	User        *DisplayUser        `json:"user,omitempty"`
	Breadcrumbs []DisplayBreadcrumb `json:"breadcrumbs,omitempty"`
	Contexts    map[string]any      `json:"contexts,omitempty"`
	Extra       map[string]any      `json:"extra,omitempty"`
	SDK         map[string]any      `json:"sdk,omitempty"`
	Payload     map[string]any      `json:"payload"`
}

// DisplayFromPayload turns a stored Sentry event JSON blob into the inspector view.
func DisplayFromPayload(raw []byte) (DisplayEvent, error) {
	parsed, err := ParseSentryEvent(raw)
	if err != nil {
		return DisplayEvent{}, err
	}
	return DisplayFromParsed(parsed), nil
}

func DisplayFromParsed(p ParsedEvent) DisplayEvent {
	m := p.Raw
	if m == nil {
		m = map[string]any{}
	}
	d := DisplayEvent{
		EventID:     p.EventID,
		Timestamp:   p.Timestamp,
		Platform:    p.Platform,
		Logger:      str(m["logger"]),
		ServerName:  str(m["server_name"]),
		Transaction: str(m["transaction"]),
		Dist:        str(m["dist"]),
		Culprit:     p.Culprit,
		Level:       p.Level,
		Environment: p.Environment,
		Release:     p.Release,
		Message:     p.Message,
		Handled:     p.Handled,
		Tags:        DeducedTags(p),
		Exceptions:  parseExceptions(m["exception"]),
		Payload:     m,
	}
	if !hasDisplayFrames(d.Exceptions) {
		if extra := parseDisplayFrames(frameList(fallbackStack(m))); len(extra) > 0 {
			if len(d.Exceptions) == 0 {
				d.Exceptions = []DisplayException{{
					Type:   p.ExceptionType,
					Value:  p.Message,
					Frames: extra,
				}}
			} else {
				d.Exceptions[len(d.Exceptions)-1].Frames = extra
			}
		}
	}
	if d.Culprit == "" {
		d.Culprit = str(m["culprit"])
	}
	d.Request = parseRequest(m["request"])
	d.User = parseUser(m["user"])
	d.Breadcrumbs = parseBreadcrumbs(m["breadcrumbs"])
	if ctx, ok := m["contexts"].(map[string]any); ok {
		d.Contexts = stripTraceContexts(ctx)
	}
	if extra, ok := m["extra"].(map[string]any); ok {
		d.Extra = extra
	}
	if sdk, ok := m["sdk"].(map[string]any); ok {
		d.SDK = sdk
	}
	return d
}

// DeducedTags copies event tags and fills environment, release, and similar
// fields that SDKs send as top-level properties rather than tags.
func DeducedTags(p ParsedEvent) map[string]string {
	if p.Raw == nil {
		p.Raw = map[string]any{}
	}
	out := map[string]string{}
	for k, v := range p.Tags {
		if k != "" && v != "" {
			out[k] = v
		}
	}
	set := func(k, v string) {
		if v != "" {
			out[k] = v
		}
	}
	set("environment", p.Environment)
	set("release", p.Release)
	set("level", p.Level)
	set("logger", str(p.Raw["logger"]))
	set("server_name", str(p.Raw["server_name"]))
	set("transaction", str(p.Raw["transaction"]))
	if p.Handled != nil {
		if *p.Handled {
			out["handled"] = "true"
		} else {
			out["handled"] = "false"
		}
	}
	if req := parseRequest(p.Raw["request"]); req != nil && req.URL != "" {
		set("url", stripQuery(req.URL))
	}
	if user := deducedUser(p.Raw["user"]); user != "" {
		set("user", user)
	}
	setContextTags(p.Raw["contexts"], set)
	return out
}

func deducedUser(v any) string {
	u := parseUser(v)
	if u == nil {
		return ""
	}
	if u.Email != "" {
		return u.Email
	}
	if u.ID != "" {
		return u.ID
	}
	return u.Username
}

func setContextTags(v any, set func(string, string)) {
	ctx, ok := v.(map[string]any)
	if !ok {
		return
	}
	set("browser", contextNameVersion(ctx["browser"]))
	set("os", contextNameVersion(ctx["os"]))
}

func contextNameVersion(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	name := str(m["name"])
	if ver := stringify(m["version"]); ver != "" && name != "" {
		return name + " " + ver
	}
	return name
}

func parseExceptions(v any) []DisplayException {
	records := exceptionRecords(v)
	if len(records) == 0 {
		return nil
	}
	out := make([]DisplayException, 0, len(records))
	for _, em := range records {
		ex := DisplayException{
			Type:   str(em["type"]),
			Value:  str(em["value"]),
			Module: str(em["module"]),
		}
		if ex.Type == "" {
			ex.Type = mechanismType(em)
		}
		if mech, ok := em["mechanism"].(map[string]any); ok {
			if h, ok := mech["handled"].(bool); ok {
				ex.Handled = &h
			}
		}
		ex.Frames = parseDisplayFrames(frameList(em["stacktrace"]))
		if ex.Frames == nil {
			ex.Frames = []DisplayFrame{}
		}
		out = append(out, ex)
	}
	return out
}

func frameList(v any) any {
	if m, ok := v.(map[string]any); ok {
		return m["frames"]
	}
	if _, ok := v.([]any); ok {
		return v
	}
	return nil
}

func hasDisplayFrames(ex []DisplayException) bool {
	for _, e := range ex {
		if len(e.Frames) > 0 {
			return true
		}
	}
	return false
}

func parseDisplayFrames(v any) []DisplayFrame {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]DisplayFrame, 0, len(arr))
	for _, item := range arr {
		fm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		f := DisplayFrame{
			Filename:    str(fm["filename"]),
			AbsPath:     str(fm["abs_path"]),
			Function:    str(fm["function"]),
			Module:      str(fm["module"]),
			ContextLine: str(fm["context_line"]),
			PreContext:  stringList(fm["pre_context"]),
			PostContext: stringList(fm["post_context"]),
		}
		f.Lineno = intPtr(fm["lineno"])
		f.Colno = intPtr(fm["colno"])
		if b, ok := fm["in_app"].(bool); ok {
			f.InApp = &b
		}
		if vars, ok := fm["vars"].(map[string]any); ok {
			f.Vars = vars
		}
		out = append(out, f)
	}
	return out
}

func parseRequest(v any) *DisplayRequest {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	r := &DisplayRequest{
		Method:      str(m["method"]),
		URL:         str(m["url"]),
		QueryString: stringify(m["query_string"]),
		Headers:     stringMap(m["headers"]),
	}
	if r.Method == "" && r.URL == "" && len(r.Headers) == 0 {
		return nil
	}
	return r
}

func parseUser(v any) *DisplayUser {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	u := &DisplayUser{
		ID:        stringify(m["id"]),
		Email:     str(m["email"]),
		Username:  str(m["username"]),
		IPAddress: str(m["ip_address"]),
	}
	if u.ID == "" && u.Email == "" && u.Username == "" && u.IPAddress == "" {
		return nil
	}
	return u
}

func parseBreadcrumbs(v any) []DisplayBreadcrumb {
	var arr []any
	switch t := v.(type) {
	case map[string]any:
		arr, _ = t["values"].([]any)
	case []any:
		arr = t
	}
	if len(arr) == 0 {
		return nil
	}
	out := make([]DisplayBreadcrumb, 0, len(arr))
	for _, item := range arr {
		bm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		b := DisplayBreadcrumb{
			Timestamp: eventTimeText(bm["timestamp"]),
			Type:      str(bm["type"]),
			Category:  str(bm["category"]),
			Level:     str(bm["level"]),
			Message:   str(bm["message"]),
		}
		if data, ok := bm["data"].(map[string]any); ok {
			b.Data = data
		}
		out = append(out, b)
	}
	return out
}

func stripTraceContexts(ctx map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range ctx {
		if k == "trace" || k == "replay" {
			continue
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func stringList(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		out = append(out, stringify(item))
	}
	return out
}

func stringMap(v any) map[string]string {
	out := map[string]string{}
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			out[k] = fieldString(val)
		}
	case []any:
		for _, item := range t {
			switch pair := item.(type) {
			case []any:
				if len(pair) >= 2 {
					out[stringify(pair[0])] = fieldString(pair[1])
				}
			case map[string]any:
				out[str(pair["key"])] = fieldString(pair["value"])
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func intPtr(v any) *int {
	switch t := v.(type) {
	case float64:
		n := int(t)
		return &n
	case int:
		return &t
	case json.Number:
		i, err := t.Int64()
		if err != nil {
			return nil
		}
		n := int(i)
		return &n
	default:
		return nil
	}
}

func stripQuery(u string) string {
	if i := indexAny(u, "?#"); i >= 0 {
		return u[:i]
	}
	return u
}

func indexAny(s, chars string) int {
	for i, r := range s {
		for _, c := range chars {
			if r == c {
				return i
			}
		}
	}
	return -1
}
