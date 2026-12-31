package outbound

import (
	"context"
	"testing"
)

type networkChangeListener struct {
	*Base
	calls int
}

func (p *networkChangeListener) OnNetworkChanged() { p.calls++ }

type rebindDevice struct {
	wireguardGoDevice
	calls int
}

func (d *rebindDevice) BindUpdate() error { d.calls++; return nil }

func TestNetworkChangeNotification(t *testing.T) {
	listener := &networkChangeListener{Base: NewBase(BaseOption{})}
	proxy := NewAutoCloseProxyAdapter(listener)
	defer proxy.Close()
	proxy.(interface{ OnNetworkChanged() }).OnNetworkChanged()
	if listener.calls != 1 {
		t.Fatalf("got %d notifications, want 1", listener.calls)
	}

	// The client is nil: a notification must not start or revive a session.
	(&OpenConnect{}).OnNetworkChanged()
	(&OpenConnect{started: true, closed: true}).OnNetworkChanged()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	device := new(rebindDevice)
	wg := &WireGuard{runCtx: ctx, device: device}
	wg.OnNetworkChanged()
	wg.initOk.Store(true)
	wg.OnNetworkChanged()
	cancel()
	wg.OnNetworkChanged()
	if device.calls != 1 {
		t.Fatalf("got %d rebinds, want 1", device.calls)
	}
}
