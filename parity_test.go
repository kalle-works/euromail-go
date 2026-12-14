package euromail

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type settingsRoundTrip func(*http.Request) (*http.Response, error)

func (f settingsRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDeliveryMetricsAndSender(t *testing.T) {
	var data AnalyticsData
	if err := json.Unmarshal([]byte(`{"total_proxy_opens":9,"total_opens":1,"open_rate_pct":null}`), &data); err != nil || data.TotalProxyOpens != 9 || data.TotalOpens != 1 || data.OpenRatePct != nil {
		t.Fatalf("%+v %v", data, err)
	}
	var msg MailboxMessage
	if err := json.Unmarshal([]byte(`{"sender_helo":"mx.example.org","sender_service":null}`), &msg); err != nil || msg.SenderHELO == nil || *msg.SenderHELO != "mx.example.org" || msg.SenderService != nil {
		t.Fatalf("%+v %v", msg, err)
	}
}

func TestSettingsRequests(t *testing.T) {
	transport := settingsRoundTrip(func(r *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]string{"PUT /v1/account/tracking": `{"open_tracking":false,"click_tracking":true}`, "PUT /v1/domains/d/sending-subdomain": `{"sending_subdomain":"mail"}`, "PATCH /v1/agent-mailboxes/m": `{"skip_spam_webhooks":false}`}
		if raw, ok := want[r.Method+" "+r.URL.Path]; !ok || strings.TrimSpace(string(body)) != raw {
			t.Fatalf("%s %s %s", r.Method, r.URL, body)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"data":` + string(body) + "}"))}, nil
	})
	c := NewClient("test", WithHTTPClient(&http.Client{Transport: transport}))
	tracking, err := c.SetAccountTracking(context.Background(), AccountTracking{ClickTracking: true})
	if err != nil || !tracking.ClickTracking || tracking.OpenTracking {
		t.Fatal(tracking, err)
	}
	d, err := c.UpdateSendingSubdomain(context.Background(), "d", "mail")
	if err != nil || d.SendingSubdomain == nil || *d.SendingSubdomain != "mail" {
		t.Fatal(d, err)
	}
	box, err := c.UpdateMailbox(context.Background(), "m", false)
	if err != nil || box.SkipSpamWebhooks {
		t.Fatal(box, err)
	}
}
