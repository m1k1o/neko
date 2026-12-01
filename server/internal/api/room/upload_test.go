package room

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/m1k1o/neko/server/pkg/types"
)

// fakeDesktop embeds the real interface so we only implement the methods uploads call.
type fakeDesktop struct {
	types.DesktopManager
	dropOk    bool
	dialogErr error
	received  []string
}

func (d *fakeDesktop) IsUploadDropEnabled() bool { return true }

func (d *fakeDesktop) DropFiles(x int, y int, files []string) bool {
	d.received = files
	return d.dropOk
}

func (d *fakeDesktop) IsFileChooserDialogEnabled() bool { return true }

func (d *fakeDesktop) IsFileChooserDialogOpened() bool { return true }

func (d *fakeDesktop) HandleFileChooserDialog(uri string) error {
	entries, err := os.ReadDir(uri)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		d.received = append(d.received, filepath.Join(uri, entry.Name()))
	}
	return d.dialogErr
}

// setTempDir points the temporary directory used for uploads to a fresh one.
func setTempDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	return dir
}

func newUploadRequest(t *testing.T) *http.Request {
	t.Helper()

	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	_ = form.WriteField("x", "10")
	_ = form.WriteField("y", "20")
	part, err := form.CreateFormFile("files", "secret.txt")
	if err != nil {
		t.Fatalf("could not create form file: %v", err)
	}
	_, _ = part.Write([]byte("secret"))
	if err := form.Close(); err != nil {
		t.Fatalf("could not close form: %v", err)
	}

	r := httptest.NewRequest(http.MethodPost, "/upload", body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	return r
}

var uploadHandlers = []struct {
	name   string
	upload func(h *RoomHandler, w http.ResponseWriter, r *http.Request) error
}{
	{"drop", (*RoomHandler).uploadDrop},
	{"dialog", (*RoomHandler).uploadDialogPost},
}

func assertEmptyDir(t *testing.T, dir string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("could not read %s: %v", dir, err)
	}
	for _, entry := range entries {
		t.Errorf("%s was left in the temporary directory", entry.Name())
	}
}

func TestUploadRemovesFilesWhenHandoverFails(t *testing.T) {
	for _, tt := range uploadHandlers {
		t.Run(tt.name, func(t *testing.T) {
			tmp := setTempDir(t)
			desktop := &fakeDesktop{dropOk: false, dialogErr: errors.New("dialog failed")}
			h := &RoomHandler{desktop: desktop}

			err := tt.upload(h, httptest.NewRecorder(), newUploadRequest(t))
			if err == nil {
				t.Fatal("upload succeeded, want an error")
			}

			if len(desktop.received) != 1 {
				t.Fatalf("desktop got %d files, want 1", len(desktop.received))
			}
			assertEmptyDir(t, tmp)
		})
	}
}

func TestUploadKeepsHandedOverFilesUntilTTL(t *testing.T) {
	ttl := uploadDirTTL
	uploadDirTTL = 200 * time.Millisecond
	t.Cleanup(func() { uploadDirTTL = ttl })

	for _, tt := range uploadHandlers {
		t.Run(tt.name, func(t *testing.T) {
			tmp := setTempDir(t)
			desktop := &fakeDesktop{dropOk: true}
			h := &RoomHandler{desktop: desktop}

			if err := tt.upload(h, httptest.NewRecorder(), newUploadRequest(t)); err != nil {
				t.Fatalf("upload failed: %v", err)
			}

			if len(desktop.received) != 1 {
				t.Fatalf("desktop got %d files, want 1", len(desktop.received))
			}
			file := desktop.received[0]

			// the browser may read the file after the request has finished
			info, err := os.Stat(file)
			if err != nil {
				t.Fatalf("uploaded file is gone right after the upload: %v", err)
			}
			if perm := info.Mode().Perm(); perm != 0600 {
				t.Errorf("uploaded file has permissions %o, want 600", perm)
			}

			deadline := time.Now().Add(5 * time.Second)
			for {
				entries, err := os.ReadDir(tmp)
				if err != nil {
					t.Fatalf("could not read %s: %v", tmp, err)
				}
				if len(entries) == 0 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("uploaded files were not removed after the TTL")
				}
				time.Sleep(20 * time.Millisecond)
			}
		})
	}
}
