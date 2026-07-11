package antispam

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shoenig/test/must"
)

func serve(t *testing.T, payload string) *httptest.Server {
	t.Helper()

	body := fmt.Sprintf(`{"response": %q}`, payload)

	ts := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, body)
		}),
	)
	t.Cleanup(ts.Close)

	return ts
}

func TestClient_Eval(t *testing.T) {
	t.Parallel()

	cases := []struct {
		response string
		exp      Flag
	}{
		{
			response: "SPAM",
			exp:      Spam,
		},
		{
			response: "OFFENSIVE",
			exp:      Offensive,
		},
		{
			response: "THREATS",
			exp:      Threats,
		},
		{
			response: "MISINFO",
			exp:      Misinformation,
		},
		{
			response: "ILLEGAL",
			exp:      Illegal,
		},
		{
			response: "NSFW",
			exp:      NSFW,
		},
		{
			response: "PRIVACY",
			exp:      Privacy,
		},
		{
			response: "NONE",
			exp:      None,
		},
		{
			response: "",
			exp:      None,
		},
		{
			response: "SPAM - with more",
			exp:      Spam,
		},
	}

	for _, tc := range cases {
		t.Run(tc.response, func(t *testing.T) {
			ts := serve(t, tc.response)

			c := New(
				&Config{Endpoint: ts.URL},
				ts.Client(),
			)

			result, err := c.Eval(t.Context(), NewComment("This is a test."))
			must.NoError(t, err)
			must.Eq(t, tc.exp, result.Flag)
			must.Positive(t, result.Elapsed)
		})
	}
}
