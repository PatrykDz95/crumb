package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/PatrykDz95/crumb/internal/chunker"
	"github.com/PatrykDz95/crumb/internal/crypto"
	"github.com/PatrykDz95/crumb/internal/node"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
	"github.com/multiformats/go-multiaddr"
)

const ProtocolPing = protocol.ID("/crumb/ping/1.0")

func main() {
	host, err := node.NewHost()
	if err != nil {
		log.Fatalf("Failed to create host: %v", err)
	}
	defer host.Close()

	for _, addr := range host.Addrs() {
		log.Printf("Listening on: %s/p2p/%s", addr, host.ID())
	}

	host.SetStreamHandler(ProtocolPing, func(s network.Stream) {
		buf := make([]byte, 1024)
		n, err := s.Read(buf)
		if err != nil {
			log.Printf("Read error: %v", err)
			return
		}
		log.Printf("Got message from %s: %s", s.Conn().RemotePeer(), string(buf[:n]))
		s.Close()
	})

	chunks, err := chunker.SplitFile("/Users/patrykdziedzioch/Desktop/projects/personal/crumb/Image.jpeg", 256*1024)
	if err != nil {
		log.Fatal(err)
	}
	for i, c := range chunks {
		log.Printf("Chunk %d: hash=%x size=%d", i, c.Hash, len(c.Data))
	}

	key := make([]byte, 32)
	_, err = rand.Read(key)
	if err != nil {
		log.Fatal(err)
	}

	encrypted, err := crypto.Encrypt(key, chunks[0].Data)
	decrypted, err := crypto.Decrypt(key, encrypted)

	log.Printf("Original size: %d", len(chunks[0].Data))
	log.Printf("Encrypted size: %d", len(encrypted))
	log.Printf("Decrypted size: %d", len(decrypted))
	log.Printf("Match: %v", bytes.Equal(chunks[0].Data, decrypted))

	if len(os.Args) > 1 {
		maddr, err := multiaddr.NewMultiaddr(os.Args[1])
		if err != nil {
			log.Fatalf("Invalid multiaddr: %v", err)
		}

		peerInfo, err := peer.AddrInfoFromP2pAddr(maddr)
		if err != nil {
			log.Fatalf("Invalid peer info: %v", err)
		}

		if err := host.Connect(context.Background(), *peerInfo); err != nil {
			log.Fatalf("Connection failed: %v", err)
		}

		s, err := host.NewStream(context.Background(), peerInfo.ID, ProtocolPing)
		if err != nil {
			log.Fatalf("Stream failed: %v", err)
		}

		s.Write([]byte("hello from crumb!"))
		s.Close()
		log.Println("Message sent!")
	}

	// tworzy kanał który dostanie sygnał gdy naciśniesz Ctrl+C
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// blokuje program dopóki nie przyjdzie sygnał
	<-sigCh
	log.Println("Shutting down...")
}
