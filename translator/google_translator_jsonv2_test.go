//go:build go1.27

package main

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/text/language"
	"google.golang.org/api/option"
)

func TestTranslateMultiJSONV2Response(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.MarshalWrite(w, map[string]any{
			"data": map[string]any{
				"translations": []map[string]string{{"translatedText": "Привет {0}{n}{t}"}},
			},
		}); err != nil {
			t.Errorf("encode translation response: %v", err)
		}
	}))
	defer server.Close()

	translations, err := translateMulti(context.Background(), language.English, language.Russian,
		[]string{"Hello {NAME}\n\t"}, option.WithoutAuthentication(), option.WithEndpoint(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if len(translations) != 1 || translations[0] != "Привет {NAME}\n\t" {
		t.Fatalf("translations = %q, want Unicode text with restored placeholder and whitespace", translations)
	}
}
