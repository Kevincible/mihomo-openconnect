package outbound

import (
	"net/netip"
	"testing"

	oc "github.com/sagernet/sing-openconnect"
)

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
