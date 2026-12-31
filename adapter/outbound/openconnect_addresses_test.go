package outbound

import (
	"net"
	"net/netip"
	"testing"

	oc "github.com/sagernet/sing-openconnect"
)

type openConnectMTUDevice struct {
	ipStack
	mtu uint32
	err error
}

func (d *openConnectMTUDevice) UpdateMTU(mtu uint32) error {
	if d.err == nil {
		d.mtu = mtu
	}
	return d.err
}

func TestOpenConnectStackMTU(t *testing.T) {
	v4 := netip.MustParsePrefix("10.32.0.2/24")
	v6 := netip.MustParsePrefix("fd32::2/64")
	device := &openConnectMTUDevice{mtu: 1400}
	s := &openConnectStack{device: device, addresses: []netip.Prefix{v4, v6}, mtu: 1400}
	config := oc.TunnelConfiguration{Addresses: []netip.Prefix{v6, v4, v4}}
	for _, mtu := range []uint32{1300, 1400} {
		config.MTU = mtu
		if ok, err := s.tryUpdateMTU(config); err != nil || !ok || !s.matches(config) || device.mtu != mtu {
			t.Fatalf("in-place update to %d: updated=%v err=%v device=%d", mtu, ok, err, device.mtu)
		}
	}
	config.MTU = 1300
	device.err = net.ErrClosed
	if ok, err := s.tryUpdateMTU(config); ok || err != net.ErrClosed || s.mtu != 1400 {
		t.Fatal("failed update was committed or its error was swallowed")
	}
	config.Addresses = []netip.Prefix{v4}
	if ok, err := s.tryUpdateMTU(config); ok || err != nil {
		t.Fatal("address change must replace the stack")
	}
	config.Addresses = s.addresses
	s.device = struct{ ipStack }{}
	if ok, err := s.tryUpdateMTU(config); ok || err != nil {
		t.Fatal("stack without UpdateMTU must use the replacement path")
	}
}

func TestOpenConnectAddressSet(t *testing.T) {
	v4 := netip.MustParsePrefix("10.32.0.2/24")
	v6 := netip.MustParsePrefix("fd32::2/64")
	s := &openConnectStack{addresses: []netip.Prefix{v4, v6}, mtu: 1400}
	for _, addresses := range [][]netip.Prefix{{v4, v6}, {v6, v4}, {v6, v4, v4}} {
		if !s.matches(oc.TunnelConfiguration{Addresses: addresses, MTU: 1400}) {
			t.Fatal("address order or duplicate replaced the stack")
		}
	}
	for _, addresses := range [][]netip.Prefix{
		{v4}, {v4, v4},
		{v4, v6, netip.MustParsePrefix("10.32.0.3/24")},
		{v4, netip.MustParsePrefix("fd32::2/48")},
		{v4, netip.MustParsePrefix("fd32::3/64")},
	} {
		if s.hasAddresses(addresses) {
			t.Fatal("address or prefix change retained the stack")
		}
	}
	if s.matches(oc.TunnelConfiguration{Addresses: []netip.Prefix{v4, v6}, MTU: 1300}) {
		t.Fatal("MTU update was not detected")
	}
}
