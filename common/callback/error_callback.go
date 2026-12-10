package callback

import (
	"errors"
	"io"
	"net"

	"github.com/metacubex/mihomo/common/atomic"
	C "github.com/metacubex/mihomo/constant"
)

func isTransferError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
		return false
	}
	return true
}

type errorCallbackConn struct {
	C.Conn
	readErr  *atomic.TypedValue[error]
	writeErr *atomic.TypedValue[error]
}

func (c *errorCallbackConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	if isTransferError(err) && c.readErr != nil && c.readErr.Load() == nil {
		c.readErr.Store(err)
	}
	return n, err
}

func (c *errorCallbackConn) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	if isTransferError(err) && c.writeErr != nil && c.writeErr.Load() == nil {
		c.writeErr.Store(err)
	}
	return n, err
}

func (c *errorCallbackConn) Upstream() any {
	return c.Conn
}

func NewErrorCallBackConn(conn C.Conn, readErr, writeErr *atomic.TypedValue[error]) C.Conn {
	return &errorCallbackConn{
		Conn:     conn,
		readErr:  readErr,
		writeErr: writeErr,
	}
}

type errorCallbackPacketConn struct {
	C.PacketConn
	readErr  *atomic.TypedValue[error]
	writeErr *atomic.TypedValue[error]
}

func (c *errorCallbackPacketConn) ReadFrom(b []byte) (int, net.Addr, error) {
	n, addr, err := c.PacketConn.ReadFrom(b)
	if isTransferError(err) && c.readErr != nil && c.readErr.Load() == nil {
		c.readErr.Store(err)
	}
	return n, addr, err
}

func (c *errorCallbackPacketConn) WriteTo(b []byte, addr net.Addr) (int, error) {
	n, err := c.PacketConn.WriteTo(b, addr)
	if isTransferError(err) && c.writeErr != nil && c.writeErr.Load() == nil {
		c.writeErr.Store(err)
	}
	return n, err
}

func (c *errorCallbackPacketConn) Upstream() any {
	return c.PacketConn
}

func NewErrorCallBackPacketConn(pc C.PacketConn, readErr, writeErr *atomic.TypedValue[error]) C.PacketConn {
	return &errorCallbackPacketConn{
		PacketConn: pc,
		readErr:    readErr,
		writeErr:   writeErr,
	}
}
