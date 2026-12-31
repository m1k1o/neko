package config

import (
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func loadFromEnv(t *testing.T, config Config, env map[string]string) {
	t.Helper()

	viper.Reset()
	viper.SetEnvPrefix("NEKO")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	for k, v := range env {
		t.Setenv(k, v)
	}

	if err := config.Init(&cobra.Command{}); err != nil {
		t.Fatal(err)
	}
	config.Set()
}

// Lists in environment variables are documented as comma-separated, but
// separating them by whitespace has to keep working too.
func TestStringListsFromEnv(t *testing.T) {
	var (
		server  Server
		webrtc  WebRTC
		capture Capture
		member  Member
	)

	tests := []struct {
		env    string
		config Config
		list   *[]string
	}{
		{"NEKO_SERVER_CORS", &server, &server.CORS},
		{"NEKO_WEBRTC_NAT1TO1", &webrtc, &webrtc.NAT1To1IPs},
		{"NEKO_CAPTURE_VIDEO_IDS", &capture, &capture.VideoIDs},
		{"NEKO_MEMBER_OAUTH_ADMIN_EMAILS", &member, &member.OAuth.AdminEmails},
		{"NEKO_MEMBER_OAUTH_USER_EMAILS", &member, &member.OAuth.UserEmails},
		{"NEKO_MEMBER_OAUTH_SCOPES", &member, &member.OAuth.Scopes},
	}

	for _, tt := range tests {
		for _, value := range []string{"first,second", "first, second", "first second"} {
			t.Run(tt.env+"="+value, func(t *testing.T) {
				loadFromEnv(t, tt.config, map[string]string{
					tt.env: value,
					// video ids are only used together with pipelines
					"NEKO_CAPTURE_VIDEO_PIPELINES": `{"first":"fakesrc","second":"fakesrc"}`,
				})

				want := []string{"first", "second"}
				if !reflect.DeepEqual(*tt.list, want) {
					t.Errorf("got %q, want %q", *tt.list, want)
				}
			})
		}
	}
}

// An empty list of user emails allows everyone to log in.
func TestLoneCommaIsNotAnEmptyList(t *testing.T) {
	member := Member{}
	loadFromEnv(t, &member, map[string]string{"NEKO_MEMBER_OAUTH_USER_EMAILS": ","})

	if len(member.OAuth.UserEmails) == 0 {
		t.Error("a lone comma was read as an empty list, which allows everyone")
	}
}
