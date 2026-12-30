package euromail

import (
	"context"
	"io"
	"net/http"
	"testing"
)

// The buyer's details are sent when given and left out when not.
func TestCreateCheckoutSendsTheBuyer(t *testing.T) {
	var body string
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/billing/checkout", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"checkout_url":"https://checkout.example/1"}}`))
	})
	client, srv := newTestClient(t, mux)
	defer srv.Close()

	params := CheckoutParams{Plan: "starter", SuccessURL: "https://a.example", CancelURL: "https://b.example"}
	if _, err := client.CreateCheckout(context.Background(), params); err != nil {
		t.Fatalf("CreateCheckout: %v", err)
	}
	if want := `{"plan":"starter","success_url":"https://a.example","cancel_url":"https://b.example"}`; body != want {
		t.Fatalf("body = %s, want %s", body, want)
	}

	params.Country, params.CompanyName, params.TaxNumber = "CL", "Acme SpA", "12.345.678-K"
	if _, err := client.CreateCheckout(context.Background(), params); err != nil {
		t.Fatalf("CreateCheckout: %v", err)
	}
	if want := `{"plan":"starter","success_url":"https://a.example","cancel_url":"https://b.example","country":"CL","company_name":"Acme SpA","tax_number":"12.345.678-K"}`; body != want {
		t.Fatalf("body = %s, want %s", body, want)
	}
}
