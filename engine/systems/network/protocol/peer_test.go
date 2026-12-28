package protocol

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/StoneTrench/CovarexEngine/engine/systems/network/emulator"
)

func Test(t *testing.T) {
	file, err := os.Create("nettest.log")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	log := slog.New(slog.NewJSONHandler(io.MultiWriter(os.Stdout, file), &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	a := emulator.NewVirtualNet(log.With("peer", "a"))
	b := emulator.NewVirtualNet(log.With("peer", "b"))

	go func() {
		time.Sleep(time.Second * 29)
		a.Close()
		b.Close()
	}()

	if err := emulator.Link(a, b, emulator.Config{
		LossRate: 0.1,
		MaxDelay: time.Millisecond * 30,
	}); err != nil {
		t.Fatal(err)
	}

	pa := NewPeer(log.With("peer", "a"), a, 1,
		func(senderId PeerId, b []byte) error {
			a.Logger().Info("received", "content", string(b))
			return nil
		},
		func(senderId PeerId) error {
			a.Logger().Info("disconnected")
			return nil
		},
	)
	pb := NewPeer(log.With("peer", "b"), b, 1,
		func(senderId PeerId, d []byte) error {
			b.Logger().Info("received", "content", string(d))
			return nil
		},
		func(senderId PeerId) error {
			b.Logger().Info("disconnected")
			return nil
		},
	)

	go func() {
		for {
			err := pa.Read()
			if err != nil {
				if errors.Is(err, emulator.ErrNetworkClosed) {
					return
				}
				a.Logger().Error("read failed", "error", err)
			}
		}
	}()

	go func() {
		for {
			err = pb.Read()
			if err != nil {
				if errors.Is(err, emulator.ErrNetworkClosed) {
					return
				}
				b.Logger().Error("read failed", "error", err)
			}
		}
	}()

	go func() {
		for range time.Tick(time.Millisecond * 300) {
			err := pa.Poll()
			if err != nil {
				if errors.Is(err, emulator.ErrNetworkClosed) {
					return
				}
				a.Logger().Error("poll failed", "error", err)
			}
			err = pb.Poll()
			if err != nil {
				if errors.Is(err, emulator.ErrNetworkClosed) {
					return
				}
				b.Logger().Error("poll failed", "error", err)
			}
		}
	}()

	tick := time.NewTicker(time.Millisecond * 10)
	defer tick.Stop()
	index := 0
	for {
		select {
		case <-tick.C:
			err := pa.SendReliable(0, []byte(fmt.Sprintf("dingus %d", index)))
			if err != nil {
				if errors.Is(err, emulator.ErrNetworkClosed) {
					return
				}
				// a.Logger().Error("send failed", "error", err)
			}
			index++
		}
	}
}
