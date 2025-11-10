# P2P Decentralized Chat

A beautiful peer-to-peer chat application built with libp2p - no servers, no middlemen, just direct connections.

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey)

## Features

- **Truly Decentralized** - Direct peer-to-peer connections using libp2p
- **Beautiful UI** - Gradient colors and smooth terminal interface
- **Private Rooms** - Password-protected chat rooms with SHA-256 encryption
- **NAT Traversal** - Automatic hole-punching and relay support
- **Real-time Presence** - See who's online instantly
- **DHT Discovery** - Automatic peer discovery via Kademlia DHT
- **Custom Nicknames** - Set your own identity

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Internet connection (for bootstrap nodes)

### Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/p2p-chat.git
cd p2p-chat

# Install dependencies
go mod download

# Build
go build -o p2pchat main.go
```

### Usage

**Join a public room:**
```bash
./p2pchat -room "general" -nick "Alice"
```

**Create/join a private room:**
```bash
./p2pchat -room "secret" -password "mypassword" -nick "Bob"
```

### Commands

- `/peers` - Show all connected peers
- `/help` - Display available commands
- Type any message and press Enter to chat!

## How It Works

```
┌─────────────┐         DHT Discovery         ┌─────────────┐
│   Peer A    │◄─────────────────────────────►│   Peer B    │
└─────────────┘                                └─────────────┘
      │                                               │
      │           GossipSub PubSub Protocol          │
      └──────────────────┬──────────────────────────┘
                         │
                    ┌────▼────┐
                    │ Peer C  │
                    └─────────┘
```

1. **Bootstrap** - Connect to libp2p bootstrap nodes
2. **Discovery** - Use DHT to find peers in the same room
3. **PubSub** - Share messages via GossipSub protocol
4. **NAT Traversal** - Automatic hole-punching for direct connections

## Advanced Options

```bash
./p2pchat \
  -room "myroom" \
  -nick "YourName" \
  -password "secret" \
  -listen "/ip4/0.0.0.0/tcp/4001" \
  -bootstrap "/ip4/x.x.x.x/tcp/4001/p2p/Qm..."
```

### Parameters

| Flag | Description | Default |
|------|-------------|---------|
| `-room` | Chat room name (required) | - |
| `-nick` | Your nickname | Random PeerID |
| `-password` | Room password for privacy | None |
| `-listen` | Multiaddr to listen on | `/ip4/0.0.0.0/tcp/0` |
| `-bootstrap` | Custom bootstrap peers | Built-in nodes |

## Security Features

- **Private Rooms**: Room IDs are hashed with password using SHA-256
- **No Central Server**: All connections are peer-to-peer
- **DHT-based Discovery**: Decentralized peer discovery
- **End-to-end Transport**: Built-in libp2p transport security

## Technical Stack

- **[libp2p](https://libp2p.io/)** - Modular peer-to-peer networking stack
- **[Kademlia DHT](https://github.com/libp2p/go-libp2p-kad-dht)** - Distributed hash table for peer discovery
- **[GossipSub](https://github.com/libp2p/specs/tree/master/pubsub/gossipsub)** - Efficient message propagation
- **[Charm Lipgloss](https://github.com/charmbracelet/lipgloss)** - Beautiful terminal styling

## Screenshots

```
▒█▀█▒▀▀▄▒█▀█▒▒▒█▀▄▒█▀▀▒█▀▀▒█▀▀▒█▀█▒▀█▀▒█▀▄▒█▀█▒█▒▒▒▀█▀▒▀▀█▒█▀▀▒█▀▄▒▒▒█▀▀▒█▒█▒█▀█▒▀█▀▒▒
▒█▀▀▒▄▀▒▒█▀▀▒▒▒█▒█▒█▀▀▒█▒▒▒█▀▀▒█▒█▒▒█▒▒█▀▄▒█▀█▒█▒▒▒▒█▒▒▄▀▒▒█▀▀▒█▒█▒▒▒█▒▒▒█▀█▒█▀█▒▒█▒▒▒
▒▀▒▒▒▀▀▀▒▀▒▒▒▒▒▀▀▒▒▀▀▀▒▀▀▀▒▀▀▀▒▀▒▀▒▒▀▒▒▀▒▀▒▀▒▀▒▀▀▀▒▀▀▀▒▀▀▀▒▀▀▀▒▀▀▒▒▒▒▀▀▀▒▀▒▀▒▀▒▀▒▒▀▒▒▒

  ✓ Node started • PeerID: QmYPz1234abcd...
  ✦ Alice joined
  ● Alice 14:30
    Hello, P2P world!
```

## Contributing

Contributions are welcome! Feel free to:

- Report bugs
- Suggest new features
- Submit pull requests

## License

MIT License - feel free to use this project for anything!

## Acknowledgments

- Built with [libp2p](https://libp2p.io/)
- Styled with [Charm](https://charm.sh/)
- Inspired by the decentralized web movement

---

<p align="center">
  Made with care by the P2P community
</p>

<p align="center">
  <a href="#quick-start">Get Started</a> •
  <a href="#how-it-works">How It Works</a> •
  <a href="#contributing">Contributing</a>
</p>
