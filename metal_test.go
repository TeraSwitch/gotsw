package gotsw

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// The API binds the power command from a JSON body ({"command":"PowerOn"}) and
// rejects a request that carries it anywhere else.
func TestSendPowerCommand_SendsCommandAsJSONBody(t *testing.T) {
	tests := []struct {
		command  PowerCommand
		wantBody string
	}{
		{PowerCommandPowerOff, `{"command":"PowerOff"}`},
		{PowerCommandPowerOn, `{"command":"PowerOn"}`},
		{PowerCommandReset, `{"command":"Reset"}`},
	}

	for _, tt := range tests {
		t.Run(string(tt.command), func(t *testing.T) {
			var got *http.Request
			var gotBody string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				got, gotBody = r, string(body)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"success":true,"result":{"id":101,"displayName":"web-01"}}`))
			}))
			defer srv.Close()

			client := New("test-key")
			client.URL, _ = url.Parse(srv.URL + "/v2/")

			resp, err := client.SendPowerCommand(context.Background(), 101, tt.command)
			if err != nil {
				t.Fatalf("SendPowerCommand: %v", err)
			}
			if resp.Result.ID != 101 {
				t.Errorf("result id = %d, want 101", resp.Result.ID)
			}

			if got.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", got.Method)
			}
			if got.URL.Path != "/v2/Metal/101/PowerCommand" {
				t.Errorf("path = %s, want /v2/Metal/101/PowerCommand", got.URL.Path)
			}
			if got.URL.RawQuery != "" {
				t.Errorf("query = %q, want none", got.URL.RawQuery)
			}
			if ct := got.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			if gotBody != tt.wantBody+"\n" {
				t.Errorf("body = %q, want %q", gotBody, tt.wantBody)
			}
		})
	}
}

func TestSendPowerCommand_ReturnsTheAPIMessageOnFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"success":false,"message":"Invalid power command. Valid options are: PowerOff, PowerOn, Reset."}`))
	}))
	defer srv.Close()

	client := New("test-key")
	client.URL, _ = url.Parse(srv.URL + "/v2/")

	_, err := client.SendPowerCommand(context.Background(), 101, PowerCommand("Bogus"))
	if err == nil || err.Error() != "Invalid power command. Valid options are: PowerOff, PowerOn, Reset." {
		t.Fatalf("err = %v, want the API message", err)
	}
}
