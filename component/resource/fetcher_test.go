package resource

import (
	"context"
	"testing"
	"time"

	"github.com/metacubex/mihomo/common/utils"
	P "github.com/metacubex/mihomo/constant/provider"
)

type blockingVehicle struct {
	P.Vehicle
	started, stopped chan struct{}
}

func (v blockingVehicle) Type() P.VehicleType { return P.HTTP }
func (v blockingVehicle) Read(ctx context.Context, hash utils.HashType) ([]byte, utils.HashType, error) {
	close(v.started)
	<-ctx.Done()
	close(v.stopped)
	return nil, hash, ctx.Err()
}

func TestFetcherCloseJoinsPullLoop(t *testing.T) {
	v := blockingVehicle{started: make(chan struct{}), stopped: make(chan struct{})}
	f := NewFetcher[string]("test", time.Hour, v, nil, nil, nil)
	f.updatedAt = time.Now()
	if err := f.startPullLoop(true); err != nil {
		t.Fatal(err)
	}
	<-v.started
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-v.stopped:
	default:
		t.Fatal("Close returned with a running pull")
	}
	if err := f.startPullLoop(true); err != context.Canceled {
		t.Fatalf("started pull after Close: %v", err)
	}
}
