package request

import (
	"context"
	"net/netip"
	"time"

	"dash/internal/model"
)

type NodeReceipt struct {
	Server     model.Server
	ReceivedAt time.Time
	IP         netip.Addr
}

type nodeKey struct{}

func WithNode(ctx context.Context, node *NodeReceipt) context.Context {
	return context.WithValue(ctx, nodeKey{}, node)
}

// NodeFromContext requires the node authentication middleware.
func NodeFromContext(ctx context.Context) *NodeReceipt {
	return ctx.Value(nodeKey{}).(*NodeReceipt)
}
