package session

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/m1k1o/neko/server/internal/config"
	"github.com/m1k1o/neko/server/pkg/types"
)

func TestSaveWhileSessionsChange(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sessions.json")
	manager := New(&config.Session{File: file})

	const total = 50

	var wg sync.WaitGroup
	for i := range total {
		id := fmt.Sprintf("session-%d", i)

		wg.Add(1)
		go func() {
			defer wg.Done()

			if _, _, err := manager.Create(id, types.MemberProfile{}); err != nil {
				t.Errorf("could not create session %s: %v", id, err)
				return
			}

			if err := manager.Update(id, types.MemberProfile{Name: id}); err != nil {
				t.Errorf("could not update session %s: %v", id, err)
			}
		}()
	}
	wg.Wait()

	loaded := New(&config.Session{File: file})
	if got := len(loaded.List()); got != total {
		t.Fatalf("got %d sessions from the file, want %d", got, total)
	}

	for i := range total {
		id := fmt.Sprintf("session-%d", i)

		session, ok := loaded.Get(id)
		if !ok {
			t.Errorf("session %s is missing from the file", id)
			continue
		}

		if name := session.Profile().Name; name != id {
			t.Errorf("session %s has name %q in the file, want %q", id, name, id)
		}
	}
}
