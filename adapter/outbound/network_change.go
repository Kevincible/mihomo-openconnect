package outbound

import "github.com/metacubex/mihomo/log"

func (p *autoCloseProxyAdapter) OnNetworkChanged() {
	if adapter, ok := p.ProxyAdapter.(interface{ OnNetworkChanged() }); ok {
		adapter.OnNetworkChanged()
	}
}

// OnNetworkChanged invalidates the transport without permanently closing the proxy.
func (o *OpenConnect) OnNetworkChanged() {
	o.mu.Lock()
	active := o.started && !o.closed
	o.mu.Unlock()
	if active {
		o.client.RestartSession()
	}
}

func (w *WireGuard) OnNetworkChanged() {
	if !w.initOk.Load() || w.runCtx.Err() != nil {
		return
	}
	w.deviceMutex.Lock()
	device := w.device
	w.deviceMutex.Unlock()
	if device, ok := device.(interface{ BindUpdate() error }); ok {
		if err := device.BindUpdate(); err != nil {
			log.Warnln("[WireGuard] rebind after network change: %s", err)
		}
	}
}
