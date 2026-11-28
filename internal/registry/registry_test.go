package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

const suggestionSchema = `{"type":"record","name":"SuggestedBookMessage","fields":[{"name":"email","type":"string"}]}`

type message struct {
	Email string `avro:"email"`
}

// stubRegistry answers the two endpoints the client uses, and stores the one schema it is given.
func stubRegistry(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/subjects/topic-value/versions":
			_ = json.NewEncoder(w).Encode(map[string]int{"id": 7})
		case r.Method == http.MethodGet && r.URL.Path == "/schemas/ids/7":
			_ = json.NewEncoder(w).Encode(map[string]string{"schema": suggestionSchema})
		default:
			http.Error(w, fmt.Sprintf("unexpected %s %s", r.Method, r.URL.Path), http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestRegisterReturnsTheSchemaID(t *testing.T) {
	client := New(stubRegistry(t).URL)

	id, err := client.Register(context.Background(), "topic-value", suggestionSchema)

	if err != nil || id != 7 {
		t.Fatalf("got id %d, err %v", id, err)
	}
}

func TestEncodeThenDecodeRoundTrips(t *testing.T) {
	client := New(stubRegistry(t).URL)
	ctx := context.Background()

	encoded, err := client.Encode(ctx, 7, message{Email: "vitest@nodejs.com"})
	if err != nil {
		t.Fatal(err)
	}
	var decoded message
	if err := client.Decode(ctx, encoded, &decoded); err != nil {
		t.Fatal(err)
	}

	if decoded.Email != "vitest@nodejs.com" {
		t.Fatalf("got %+v", decoded)
	}
	if id, _ := SchemaID(encoded); id != 7 {
		t.Fatalf("expected schema id 7 in the message, got %d", id)
	}
}

func TestDecodeRejectsAMessageWithoutTheMagicByte(t *testing.T) {
	err := New(stubRegistry(t).URL).Decode(context.Background(), []byte("{}"), &message{})

	if err != ErrNotConfluentWireFormat {
		t.Fatalf("expected ErrNotConfluentWireFormat, got %v", err)
	}
}
