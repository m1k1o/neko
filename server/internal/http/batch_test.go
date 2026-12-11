package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/m1k1o/neko/server/internal/api"
	"github.com/m1k1o/neko/server/internal/config"
	"github.com/m1k1o/neko/server/internal/member"
	"github.com/m1k1o/neko/server/internal/session"
	"github.com/m1k1o/neko/server/pkg/types"
)

func TestBatchWithPathPrefix(t *testing.T) {
	for _, pathPrefix := range []string{"", "/", "/neko"} {
		t.Run("prefix="+pathPrefix, func(t *testing.T) {
			memberConfig := &config.Member{Provider: "multiuser"}
			sessionManager := session.New(&config.Session{
				Cookie: config.SessionCookie{Enabled: true, Name: "NEKO_SESSION", Expiration: time.Hour},
			})
			serverConfig := &config.Server{PathPrefix: pathPrefix}
			apiManager := api.New(sessionManager, member.New(sessionManager, memberConfig), nil, nil, memberConfig, serverConfig)
			manager := New(testWebSocketManager{}, apiManager, serverConfig, memberConfig)

			_, token, err := sessionManager.Create("user-123", types.MemberProfile{CanLogin: true})
			if err != nil {
				t.Fatal(err)
			}

			// batch paths are relative to the API, without the server path prefix
			body := `[{"path":"/api/whoami","method":"GET"}]`
			request := httptest.NewRequest(http.MethodPost, strings.TrimSuffix(pathPrefix, "/")+"/api/batch", strings.NewReader(body))
			request.AddCookie(&http.Cookie{Name: "NEKO_SESSION", Value: token})
			recorder := httptest.NewRecorder()
			manager.router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("batch status = %d, body = %q", recorder.Code, recorder.Body.String())
			}

			var responses []BatchResponse
			if err := json.Unmarshal(recorder.Body.Bytes(), &responses); err != nil {
				t.Fatalf("batch body = %q: %v", recorder.Body.String(), err)
			}
			if len(responses) != 1 {
				t.Fatalf("got %d responses, want 1", len(responses))
			}
			if responses[0].Status != http.StatusOK {
				t.Fatalf("whoami status = %d, body = %s", responses[0].Status, responses[0].Body)
			}

			var whoami struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(responses[0].Body, &whoami); err != nil {
				t.Fatal(err)
			}
			if whoami.ID != "user-123" {
				t.Fatalf("whoami id = %q", whoami.ID)
			}
		})
	}
}
