package member

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/m1k1o/neko/server/pkg/types"
)

type overlapProvider struct {
	types.MemberProvider
	active     atomic.Int32
	overlapped atomic.Bool
}

func (p *overlapProvider) enter() {
	if p.active.Add(1) > 1 {
		p.overlapped.Store(true)
	}
	time.Sleep(time.Millisecond)
	p.active.Add(-1)
}

func (p *overlapProvider) Authenticate(username string, password string) (string, types.MemberProfile, error) {
	p.enter()
	return "", types.MemberProfile{}, types.ErrMemberDoesNotExist
}

func (p *overlapProvider) Insert(username string, password string, profile types.MemberProfile) (string, error) {
	p.enter()
	return username, nil
}

func TestLoginDoesNotOverlapProviderWrites(t *testing.T) {
	provider := &overlapProvider{}
	manager := &MemberManagerCtx{provider: provider}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for range 50 {
			manager.Login("user", "password")
		}
	}()

	go func() {
		defer wg.Done()
		for range 50 {
			manager.Insert("user", "password", types.MemberProfile{})
		}
	}()

	wg.Wait()

	if provider.overlapped.Load() {
		t.Error("login used the member provider while another call was using it")
	}
}
