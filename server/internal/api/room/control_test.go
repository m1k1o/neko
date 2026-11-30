package room

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/m1k1o/neko/server/internal/config"
	"github.com/m1k1o/neko/server/internal/session"
	"github.com/m1k1o/neko/server/pkg/auth"
	"github.com/m1k1o/neko/server/pkg/types"
)

func giveRequest(by types.Session, targetId string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/room/control/give/"+targetId, nil)
	r = r.WithContext(auth.SetSession(r, by))

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("sessionId", targetId)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestControlGive(t *testing.T) {
	tests := []struct {
		name        string
		profile     types.MemberProfile
		privateMode bool
		wantErr     bool
	}{
		{
			name:    "can host",
			profile: types.MemberProfile{CanHost: true},
		},
		{
			name:    "cannot host",
			profile: types.MemberProfile{},
			wantErr: true,
		},
		{
			name:        "can host in private mode",
			profile:     types.MemberProfile{CanHost: true},
			privateMode: true,
			wantErr:     true,
		},
		{
			name:        "admin in private mode",
			profile:     types.MemberProfile{CanHost: true, IsAdmin: true},
			privateMode: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sessions := session.New(&config.Session{PrivateMode: tt.privateMode})

			admin, _, err := sessions.Create("admin", types.MemberProfile{CanHost: true, IsAdmin: true})
			if err != nil {
				t.Fatalf("could not create admin session: %v", err)
			}

			target, _, err := sessions.Create("target", tt.profile)
			if err != nil {
				t.Fatalf("could not create target session: %v", err)
			}

			h := &RoomHandler{sessions: sessions}
			err = h.controlGive(httptest.NewRecorder(), giveRequest(admin, target.ID()))
			if (err != nil) != tt.wantErr {
				t.Fatalf("controlGive() error = %v, wantErr %v", err, tt.wantErr)
			}

			if target.IsHost() == tt.wantErr {
				t.Errorf("target is host = %v, want %v", target.IsHost(), !tt.wantErr)
			}
		})
	}
}
