package emulator

import (
	"context"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"math/rand"
	"os"
	"slices"
	"time"
)

var ErrNetworkNotLinked = errors.New("network channel not linked")
var ErrNetworkNotInit = errors.New("network was not initialized")
var ErrNetworkClosed = errors.New("network closed")
var ErrNetworkNil = errors.New("nil network")

type Config struct {
	LossRate float64
	MaxDelay time.Duration
}

// VirtualNet simulates a thread safe connection.
//
// Can shuffle packet arrival, simulate packet loss or delay.
type VirtualNet struct {
	logger *slog.Logger
	ctx    context.Context
	cancel func()
	cRead  chan []byte
	cWrite chan []byte
}

var _ io.ReadWriter = (*VirtualNet)(nil)

func NewVirtualNet(logger *slog.Logger) *VirtualNet {
	ctx, cancel := context.WithCancel(context.Background())
	return &VirtualNet{
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
		cRead:  make(chan []byte, 100),
		cWrite: make(chan []byte, 100),
	}
}

func (v *VirtualNet) Logger() *slog.Logger {
	return v.logger
}

func (v *VirtualNet) Read(b []byte) (int, error) {
	if err := v.ctx.Err(); err != nil {
		return 0, ErrNetworkClosed
	}
	if len(b) == 0 {
		return 0, nil
	}
	if v.cRead == nil {
		return 0, ErrNetworkNotLinked
	}

	timeout := time.NewTimer(time.Second)
	defer timeout.Stop()

	for {
		select {
		case packet, ok := <-v.cRead:
			if !ok {
				return 0, io.EOF
			}

			n := copy(b, packet)
			if n != 0 {
				return n, nil
			}
		case <-timeout.C:
			return 0, os.ErrDeadlineExceeded
		case <-v.ctx.Done():
			return 0, ErrNetworkClosed
		}
	}
}
func (v *VirtualNet) Write(b []byte) (int, error) {
	if err := v.ctx.Err(); err != nil {
		return 0, ErrNetworkClosed
	}
	if v.cWrite == nil {
		return 0, ErrNetworkNotInit
	}
	select {
	case v.cWrite <- slices.Clone(b):
	case <-v.ctx.Done():
		return 0, ErrNetworkClosed
	}
	return len(b), nil
}
func (v *VirtualNet) Close() error {
	if err := v.ctx.Err(); err != nil {
		return ErrNetworkClosed
	}
	v.cancel()
	return nil
}

// Link links the two networks. This is not thread safe.
func Link(a, b *VirtualNet, cfg Config) error {
	if a == nil || b == nil {
		return ErrNetworkNil
	}
	if a.ctx == nil || b.ctx == nil {
		return ErrNetworkNotInit
	}
	if err := a.ctx.Err(); err != nil {
		return ErrNetworkClosed
	}
	if err := b.ctx.Err(); err != nil {
		return ErrNetworkClosed
	}
	go func() {
		for {
			select {
			case <-a.ctx.Done():
				return
			case <-b.ctx.Done():
				return
			case pck := <-a.cWrite:
				a.logger.Debug("forwarding", "packet", hex.EncodeToString(pck))
				forward(b.ctx, a.logger, b.cRead, pck, cfg)
			case pck := <-b.cWrite:
				b.logger.Debug("forwarding", "packet", hex.EncodeToString(pck))
				forward(a.ctx, b.logger, a.cRead, pck, cfg)
			}
		}
	}()

	return nil
}

func forward(ctx context.Context, log *slog.Logger, dst chan<- []byte, b []byte, cfg Config) {
	if rand.Float64() < cfg.LossRate {
		log.Debug("packet lost", "packet", hex.EncodeToString(b))
		return
	}
	go func() {
		if cfg.MaxDelay > 0 {
			delay := time.Duration(rand.Int63n(int64(cfg.MaxDelay) + 1))
			t := time.NewTimer(delay)
			defer t.Stop()
			select {
			case <-t.C:
			case <-ctx.Done():
				return
			}
		}
		select {
		case dst <- b:
		case <-ctx.Done():
			return
		}
	}()
}
