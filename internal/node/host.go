package node

import (
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
)

func NewHost() (host.Host, error) {
	return libp2p.New()
}
