package parinfinity

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var ctx = context.Background()
var run = fmt.Sprint("go", time.Now().UnixNano())

func api() string {
	if a := os.Getenv("FAKE_API"); a != "" {
		return a
	}
	return "http://127.0.0.1:8099"
}

func client(t *testing.T, scenario string, o Options) *Client {
	t.Helper()
	o.Host = api() + "/" + run + "/" + scenario + "/api/v1"
	c, err := New("test-key", &o)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func get(t *testing.T, path string, into any) {
	t.Helper()
	r, err := http.Get(api() + path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(into); err != nil {
		t.Fatal(err)
	}
}

type call struct{ Method, Path, Auth, Agent, Body string }

func calls(t *testing.T, scenario string) (c []call) {
	get(t, "/"+run+"/"+scenario+"/_calls", &c)
	for i := range c {
		c[i].Body = strings.TrimSpace(c[i].Body)
	}
	return
}

func send(c *Client) error {
	_, err := c.SendSMS(ctx, *NewSmsSend("12025550123", "Hi", "b"))
	return err
}

func status(err error) int { s, _ := ErrorInfo(err); return s }

func TestSendAndReusedConnection(t *testing.T) {
	c := client(t, "reused-drop", Options{})
	sent, err := c.SendSMS(ctx, *NewSmsSend("12025550123", "Hi", "b"))
	if err != nil || sent.OriginationMessageId.String == nil || *sent.OriginationMessageId.String != "acba1293an" {
		t.Fatal(err, sent)
	}
	if err := send(c); !errors.Is(err, ErrResultUnknown) {
		t.Fatal(err)
	}
	got := calls(t, "reused-drop")
	want := call{"POST", "/api/v1/sms/send/", "test-key", "parinfinity-go/0.2.0", `{"bind_name":"b","message":"Hi","to":"12025550123"}`}
	if len(got) != 2 || got[0] != want {
		t.Fatalf("%d calls: %+v", len(got), got)
	}
}

func TestEveryEndpoint(t *testing.T) {
	var ops []struct {
		ID, Tag, Type string
		Params        []struct {
			Name, In string
			Value    any
		}
		Body json.RawMessage
		Form []struct {
			Name  string
			File  bool
			Value any
		}
	}
	get(t, "/_ops", &ops)
	if len(ops) != 61 {
		t.Fatal(len(ops))
	}
	c := reflect.ValueOf(client(t, "ok", Options{}).APIClient).Elem()
	low := func(s string) string { return strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(s)) }
	method := func(v reflect.Value, name string) reflect.Value {
		for i := 0; i < v.NumMethod(); i++ {
			if low(v.Type().Method(i).Name) == low(name) {
				return v.Method(i)
			}
		}
		return reflect.Value{}
	}
	for _, op := range ops {
		t.Run(op.ID, func(t *testing.T) {
			m := method(c.FieldByName(op.Tag+"API"), op.ID)
			if !m.IsValid() {
				t.Fatal("no SDK method")
			}
			args := []reflect.Value{reflect.ValueOf(ctx)}
			for _, p := range op.Params {
				if p.In == "path" {
					args = append(args, reflect.ValueOf(p.Value))
				}
			}
			r := m.Call(args)[0]
			set := func(name string, v reflect.Value) { r = method(r, name).Call([]reflect.Value{v})[0] }
			for _, p := range op.Params {
				if p.In != "path" {
					set(p.Name, reflect.ValueOf(p.Value))
				}
			}
			for _, f := range op.Form {
				if !f.File {
					set(f.Name, reflect.ValueOf(f.Value))
					continue
				}
				path := filepath.Join(t.TempDir(), "a.pdf")
				os.WriteFile(path, []byte("file-content"), 0o600)
				file, _ := os.Open(path)
				set(f.Name, reflect.ValueOf(file))
			}
			if string(op.Body) != "null" {
				for i := 0; i < r.NumMethod(); i++ {
					if r.Type().Method(i).Name != "Execute" && r.Method(i).Type().In(0).Kind() != reflect.String {
						v := reflect.New(r.Method(i).Type().In(0))
						if err := json.Unmarshal(op.Body, v.Interface()); err != nil {
							t.Fatal(err)
						}
						r = r.Method(i).Call([]reflect.Value{v.Elem()})[0]
						break
					}
				}
			}
			out := r.MethodByName("Execute").Call(nil)
			if err := out[2]; !err.IsNil() {
				e := err.Interface().(error)
				var g *GenericOpenAPIError
				if errors.As(e, &g) {
					t.Fatal(e, string(g.Body()))
				}
				t.Fatal(e)
			}
			if out[0].IsNil() {
				t.Fatal("no result")
			}
		})
	}
}

func TestRateLimit(t *testing.T) {
	if err := send(client(t, "limited", Options{})); err != nil {
		t.Fatal(err)
	}
	if err := send(client(t, "limited-always", Options{MaxRetries: 1})); status(err) != 429 {
		t.Fatal(err)
	}
	if err := send(client(t, "limited-long", Options{})); status(err) != 429 {
		t.Fatal(err)
	}
	if a, b, c := len(calls(t, "limited")), len(calls(t, "limited-always")), len(calls(t, "limited-long")); a != 2 || b != 2 || c != 1 {
		t.Fatal(a, b, c)
	}
}

func TestNeverRepeatsASend(t *testing.T) {
	for _, s := range []string{"slow", "drop"} {
		if err := send(client(t, s, Options{Timeout: 700 * time.Millisecond})); !errors.Is(err, ErrResultUnknown) || errors.Is(err, ErrConnectionFailed) {
			t.Fatal(s, err)
		}
		if n := len(calls(t, s)); n != 1 {
			t.Fatal(s, n)
		}
	}
	if err := send(client(t, "e500", Options{})); status(err) != 500 || len(calls(t, "e500")) != 1 {
		t.Fatal(err)
	}
}

func TestErrors(t *testing.T) {
	_, err := client(t, "e401", Options{}).Balance(ctx)
	if _, reason := ErrorInfo(err); status(err) != 401 || reason != "Invalid token" || strings.Contains(err.Error(), "test-key") {
		t.Fatal(err)
	}
	if _, err := client(t, "bad-signature", Options{}).Balance(ctx); !errors.Is(err, ErrInvalidSignature) {
		t.Fatal(err)
	}
	if _, err := client(t, "redirect", Options{}).Balance(ctx); err == nil || len(calls(t, "stolen")) != 0 {
		t.Fatal(err)
	}
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	l.Close()
	c, _ := New("k", &Options{Host: "http://" + l.Addr().String()})
	if _, err := c.Balance(ctx); !errors.Is(err, ErrConnectionFailed) {
		t.Fatal(err)
	}
	if _, err := New(" ", nil); err == nil {
		t.Fatal("empty key")
	}
	if _, err := New("k", &Options{Host: "http://api.par-infinity.com/api/v1"}); err == nil {
		t.Fatal("http")
	}
}

func TestNotFound(t *testing.T) {
	c := client(t, "empty", Options{})
	if _, _, err := c.NumbersAPI.InboundOrder(ctx, "x").Execute(); status(err) != 404 {
		t.Fatal(err)
	}
	if _, _, err := c.WhatsAppAPI.WhatsappTemplate(ctx, "x").Execute(); status(err) != 404 {
		t.Fatal(err)
	}
	if r, _, err := c.NumbersAPI.InboundOrders(ctx).Execute(); err != nil || len(r.Data) != 0 {
		t.Fatal(err)
	}
	if _, _, err := c.AccountAPI.KycTypes(ctx).Execute(); err != nil {
		t.Fatal(err)
	}
}

func TestTrunkUpdateSendsOnlyWhatWasSet(t *testing.T) {
	c := client(t, "update", Options{})
	a, b := NewUpdateInboundTrunkRequest(), NewUpdateInboundTrunkRequest()
	a.SetLabel("New")
	b.SetStrip(0)
	b.SetPrefix("")
	for _, u := range []*UpdateInboundTrunkRequest{a, b} {
		if _, _, err := c.NumbersAPI.InboundTrunkUpdate(ctx, "t").UpdateInboundTrunkRequest(*u).Execute(); err != nil {
			t.Fatal(err)
		}
	}
	if got := calls(t, "update"); got[0].Body != `{"label":"New"}` || got[1].Body != `{"prefix":"","strip":0}` {
		t.Fatal(got)
	}
}

func TestRecording(t *testing.T) {
	f, _, err := client(t, "recording", Options{}).VoiceAPI.GetCallRecording(ctx, "call-123").Execute()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	if b, _ := io.ReadAll(f); string(b) != "ID3\x00\xff\r\n" {
		t.Fatalf("%q", b)
	}
}

func TestWebhook(t *testing.T) {
	body := []byte(`{"event_id":"1"}`)
	headers := func(at time.Time) http.Header {
		ts := fmt.Sprint(at.Unix())
		mac := hmac.New(sha256.New, []byte("s"))
		mac.Write([]byte(ts + "." + string(body)))
		h := http.Header{}
		h.Set("X-Webhook-Timestamp", ts)
		h.Set("X-Webhook-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
		return h
	}
	now := headers(time.Now())
	if !VerifyWebhook("s", now, body, 0) {
		t.Fatal("valid refused")
	}
	if VerifyWebhook("x", now, body, 0) || VerifyWebhook("s", now, append(body, ' '), 0) ||
		VerifyWebhook("s", headers(time.Now().Add(-400*time.Second)), body, 0) || VerifyWebhook("s", http.Header{}, body, 0) || VerifyWebhook("", now, body, 0) {
		t.Fatal("invalid accepted")
	}
}

func TestUploadIsRepeatedWholeAfter429(t *testing.T) {
	c, _ := New("test-key", &Options{Host: api() + "/" + run + "u/limited/api/v1"})
	path := filepath.Join(t.TempDir(), "a.mp3")
	os.WriteFile(path, []byte("file-content"), 0o600)
	file, _ := os.Open(path)
	if _, _, err := c.AIAPI.CreateTranscription(ctx).IdempotencyKey("order-1042-summary").File(file).Model("your-model").Execute(); err != nil {
		t.Fatal(err)
	}
}

func TestChatTextImagesAndErrors(t *testing.T) {
	chat := func(scenario string, content any, stream bool) error {
		m := NewChatMessage("user")
		m.SetContent(content)
		q := NewOpenAIChatRequest("m", []ChatMessage{*m})
		if stream {
			q.SetStream(true)
		}
		_, _, err := client(t, scenario, Options{}).AIAPI.CreateOpenAIChatCompletion(ctx).OpenAIChatRequest(*q).Execute()
		return err
	}
	image := NewChatContentPart("image_url")
	image.SetImageUrl(*NewChatContentPartImageUrl("https://example.com/a.png"))
	for _, content := range []any{"Hello", []ChatContentPart{*image}} {
		if err := chat("chat", content, false); err != nil {
			t.Fatal(err)
		}
	}
	got := calls(t, "chat")
	if !strings.Contains(got[0].Body, `"content":"Hello"`) || !strings.Contains(got[1].Body, `"content":[{"image_url":{"url":"https://example.com/a.png"},"type":"image_url"}]`) {
		t.Fatal(got)
	}
	if code, reason := ErrorInfo(chat("ai-error", "Hello", false)); code != 404 || reason != "This model does not exist" {
		t.Fatal(code, reason)
	}
	// The README says that these do not work. When this fails, they do: change the README.
	if err := chat("stream", "Hello", true); err == nil {
		t.Fatal("stream works")
	}
	m := NewChatMessage("user")
	m.SetContent("Hello")
	if _, _, err := client(t, "stream", Options{}).AIAPI.CreateChatCompletion(ctx).ChatCompletionRequest(*NewChatCompletionRequest("m", []ChatMessage{*m})).Execute(); err == nil {
		t.Fatal("stream works")
	}
	path := filepath.Join(t.TempDir(), "a.mp3")
	os.WriteFile(path, []byte("x"), 0o600)
	file, _ := os.Open(path)
	if _, _, err := client(t, "text", Options{}).AIAPI.CreateOpenAITranscription(ctx).File(file).Model("m").ResponseFormat("text").Execute(); err == nil {
		t.Fatal("plain text works")
	}
}
