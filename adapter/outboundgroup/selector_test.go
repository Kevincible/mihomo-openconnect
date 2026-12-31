package outboundgroup

import (
	"testing"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/adapter/outbound"
	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"
)

type selectorProvider struct {
	P.ProxyProvider
	proxies []C.Proxy
}

func (p selectorProvider) Version() uint32    { return 1 }
func (p selectorProvider) Proxies() []C.Proxy { return p.proxies }

func TestSelectorConcurrentSelection(t *testing.T) {
	provider := selectorProvider{proxies: []C.Proxy{
		adapter.NewProxy(outbound.NewDirect()), adapter.NewProxy(outbound.NewReject()),
	}}
	s, err := NewSelector(GroupCommonOption{}, SelectorOption{DefaultSelected: "REJECT"}, nil, []P.ProxyProvider{provider})
	if err != nil || s.Now() != "REJECT" {
		t.Fatalf("default selection failed: %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 1000 {
			s.ForceSet("missing")
			if err := s.Set("REJECT"); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	for range 1000 {
		if name := s.Now(); name != "DIRECT" && name != "REJECT" {
			t.Errorf("invalid selection %q", name)
		}
	}
	<-done
	if s.Set("missing") == nil || s.Now() != "REJECT" {
		t.Fatal("invalid selection changed the selected proxy")
	}
	s.ForceSet("missing")
	if s.Now() != "DIRECT" {
		t.Fatal("missing selection should fall back to the first proxy")
	}
}
