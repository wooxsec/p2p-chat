package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/libp2p/go-libp2p"
	dht "github.com/libp2p/go-libp2p-kad-dht"
	pubsub "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/discovery/routing"
	"github.com/libp2p/go-libp2p/p2p/discovery/util"
	"github.com/multiformats/go-multiaddr"
)

// Gradient color palette
var (
	gradientPurple = lipgloss.Color("#8B5CF6")
	gradientPink   = lipgloss.Color("#EC4899")
	gradientBlue   = lipgloss.Color("#3B82F6")
	gradientGreen  = lipgloss.Color("#10B981")
	gradientYellow = lipgloss.Color("#F59E0B")
	gradientOrange = lipgloss.Color("#F97316")

	mutedGray = lipgloss.Color("#6B7280")
	lightText = lipgloss.Color("#F3F4F6")
	darkBg    = lipgloss.Color("#1A1B26")

	userColors = []lipgloss.Color{
		gradientPurple,
		gradientPink,
		gradientBlue,
		gradientGreen,
		gradientYellow,
		gradientOrange,
	}
)

// Message types
type Message struct {
	Type      string `json:"type"`
	From      string `json:"from"`
	Nickname  string `json:"nickname"`
	Content   string `json:"content"`
	Timestamp int64  `json:"timestamp"`
	MessageID string `json:"message_id"`
}

// Peer registry
type PeerRegistry struct {
	mu           sync.RWMutex
	peers        map[peer.ID]string
	seenPeers    map[peer.ID]bool
	myNick       string
	myPeerID     peer.ID
	seenMessages map[string]time.Time
	colorMap     map[string]int
	colorIndex   int
}

func NewPeerRegistry() *PeerRegistry {
	pr := &PeerRegistry{
		peers:        make(map[peer.ID]string),
		seenPeers:    make(map[peer.ID]bool),
		seenMessages: make(map[string]time.Time),
		colorMap:     make(map[string]int),
		colorIndex:   0,
	}

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			pr.cleanupOldMessages()
		}
	}()

	return pr
}

func (pr *PeerRegistry) cleanupOldMessages() {
	pr.mu.Lock()
	defer pr.mu.Unlock()
	cutoff := time.Now().Add(-1 * time.Minute)
	for msgID, ts := range pr.seenMessages {
		if ts.Before(cutoff) {
			delete(pr.seenMessages, msgID)
		}
	}
}

func (pr *PeerRegistry) SetSelf(id peer.ID, nick string) {
	pr.mu.Lock()
	defer pr.mu.Unlock()
	pr.myPeerID = id
	pr.myNick = nick
	pr.peers[id] = nick
	pr.seenPeers[id] = true
}

func (pr *PeerRegistry) HasSeenMessage(msgID string) bool {
	pr.mu.Lock()
	defer pr.mu.Unlock()
	if _, seen := pr.seenMessages[msgID]; seen {
		return true
	}
	pr.seenMessages[msgID] = time.Now()
	return false
}

func (pr *PeerRegistry) IsNewPeer(id peer.ID) bool {
	pr.mu.Lock()
	defer pr.mu.Unlock()
	if id == pr.myPeerID {
		return false
	}
	if pr.seenPeers[id] {
		return false
	}
	pr.seenPeers[id] = true
	return true
}

func (pr *PeerRegistry) Add(id peer.ID, nick string) {
	pr.mu.Lock()
	defer pr.mu.Unlock()
	pr.peers[id] = nick
	if _, exists := pr.colorMap[nick]; !exists {
		pr.colorMap[nick] = pr.colorIndex % len(userColors)
		pr.colorIndex++
	}
}

func (pr *PeerRegistry) Remove(id peer.ID) {
	pr.mu.Lock()
	defer pr.mu.Unlock()
	delete(pr.peers, id)
	delete(pr.seenPeers, id)
}

func (pr *PeerRegistry) Get(id peer.ID) string {
	pr.mu.RLock()
	defer pr.mu.RUnlock()
	if nick, ok := pr.peers[id]; ok {
		return nick
	}
	return id.ShortString()[:8]
}

func (pr *PeerRegistry) GetPrompt() string {
	pr.mu.RLock()
	defer pr.mu.RUnlock()
	return lipgloss.NewStyle().
		Foreground(gradientPurple).
		Bold(true).
		Render("✦ " + pr.myNick + " → ")
}

func (pr *PeerRegistry) GetUserColorIndex(nickname string) int {
	pr.mu.RLock()
	defer pr.mu.RUnlock()
	if idx, ok := pr.colorMap[nickname]; ok {
		return idx
	}
	return 0
}

func (pr *PeerRegistry) List() map[peer.ID]string {
	pr.mu.RLock()
	defer pr.mu.RUnlock()
	list := make(map[peer.ID]string)
	for k, v := range pr.peers {
		list[k] = v
	}
	return list
}

// Bootstrap nodes
var defaultBootstrapPeers = []string{
	"/dnsaddr/bootstrap.libp2p.io/p2p/QmNnooDu7bfjPFoTZYxMNLWUQJyrVwtbZg5gBMjTezGAJN",
	"/dnsaddr/bootstrap.libp2p.io/p2p/QmQCU2EcMqAqQPR2i9bChDtGNJchTbq5TbXJJ16u19uLTa",
	"/dnsaddr/bootstrap.libp2p.io/p2p/QmbLHAnMoJPWSCR5Zhtx6BHJX9KiKNN6tpvbUcqanj75Nb",
	"/dnsaddr/bootstrap.libp2p.io/p2p/QmcZf59bWwK5XFi76CZX8cbJ4BhTzzA3gU1ZjYZcYW3dwt",
	"/ip4/104.131.131.82/tcp/4001/p2p/QmaCpDMGvV2BGHeYERUEnRQAwe3N8SzbUtfsmvsqQLuvuJ",
}

func renderBanner() string {
	banner := `
░█▀█░▀▀▄░█▀█░░░█▀▄░█▀▀░█▀▀░█▀▀░█▀█░▀█▀░█▀▄░█▀█░█░░░▀█▀░▀▀█░█▀▀░█▀▄░░░█▀▀░█░█░█▀█░▀█▀░░
░█▀▀░▄▀░░█▀▀░░░█░█░█▀▀░█░░░█▀▀░█░█░░█░░█▀▄░█▀█░█░░░░█░░▄▀░░█▀▀░█░█░░░█░░░█▀█░█▀█░░█░░░
░▀░░░▀▀▀░▀░░░░░▀▀░░▀▀▀░▀▀▀░▀▀▀░▀░▀░░▀░░▀░▀░▀░▀░▀▀▀░▀▀▀░▀▀▀░▀▀▀░▀▀░░░░▀▀▀░▀░▀░▀░▀░░▀░░░`

	title := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#8B5CF6")). // gradientPurple
		Background(lipgloss.Color("#1A1B26")). // darkBg
		Bold(true).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#EC4899")). // gradientPink
		Render(banner)

	return "\n" + title + "\n"
}

func renderPrompt(nickname string) string {
	return lipgloss.NewStyle().
		Foreground(gradientPurple).
		Bold(true).
		Render("✦ " + nickname + " → ")
}

func renderJoinMessage(nickname string) {
	style := lipgloss.NewStyle().Foreground(gradientGreen).Bold(true)
	fmt.Println(style.Render("  ✦ " + nickname + " joined"))
}

func renderLeaveMessage(nickname string) {
	style := lipgloss.NewStyle().Foreground(gradientPink).Bold(true)
	fmt.Println(style.Render("  ✦ " + nickname + " left"))
}

func renderChatMessage(nickname, content string, timestamp int64, colorIdx int, isSelf bool) {
	timeStr := time.Unix(timestamp, 0).Format("15:04")

	nameStyle := lipgloss.NewStyle().
		Foreground(userColors[colorIdx%len(userColors)]).
		Bold(true)

	timeStyle := lipgloss.NewStyle().
		Foreground(mutedGray).
		Italic(true)

	contentStyle := lipgloss.NewStyle().
		Foreground(lightText)

	fmt.Println("  " + nameStyle.Render("● "+nickname) + " " +
		timeStyle.Render(timeStr))
	fmt.Println("  " + contentStyle.Render("  "+content))
}

func renderPeerList(h host.Host, registry *PeerRegistry) {
	peerList := registry.List()

	headerStyle := lipgloss.NewStyle().
		Foreground(gradientPurple).
		Bold(true).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(gradientPink).
		Padding(0, 2)

	fmt.Println("\n" + headerStyle.Render("Connected Peers: "+fmt.Sprintf("%d", len(peerList))))

	for peerID, nickname := range peerList {
		colorIdx := registry.GetUserColorIndex(nickname)

		if peerID == h.ID() {
			fmt.Println(lipgloss.NewStyle().Foreground(gradientGreen).Bold(true).
				Render("  ★ " + nickname + " (you)"))
		} else {
			fmt.Println(lipgloss.NewStyle().Foreground(userColors[colorIdx%len(userColors)]).
				Render("  ● " + nickname))
		}
	}
	fmt.Println()
}

func renderHelp() {
	headerStyle := lipgloss.NewStyle().
		Foreground(gradientPurple).
		Bold(true).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(gradientPink).
		Padding(0, 2)

	fmt.Println("\n" + headerStyle.Render("✦ Commands"))
	fmt.Println(lipgloss.NewStyle().Foreground(gradientBlue).
		Render("  /peers → Show connected peers"))
	fmt.Println(lipgloss.NewStyle().Foreground(gradientBlue).
		Render("  /help  → Show this menu"))
	fmt.Println()
}

func printInfo(message string) {
	fmt.Println(lipgloss.NewStyle().Foreground(gradientBlue).Render("  ✦ " + message))
}

func printSuccess(message string) {
	fmt.Println(lipgloss.NewStyle().Foreground(gradientGreen).Render("  ✓ " + message))
}

func printError(message string) {
	fmt.Println(lipgloss.NewStyle().Foreground(gradientPink).Render("  ✗ " + message))
}

func animateLoading(message string, duration time.Duration) {
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	start := time.Now()
	i := 0

	spinnerStyle := lipgloss.NewStyle().Foreground(gradientPurple).Bold(true)

	for time.Since(start) < duration {
		frame := spinnerStyle.Render(frames[i%len(frames)])
		fmt.Printf("\r  %s %s", frame, message)
		time.Sleep(80 * time.Millisecond)
		i++
	}
	fmt.Print("\r")
}

// main apps

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	listen := flag.String("listen", "/ip4/0.0.0.0/tcp/0", "multiaddr to listen on")
	nick := flag.String("nick", "", "nickname (default: random PeerID prefix)")
	room := flag.String("room", "", "chat room name")
	password := flag.String("password", "", "room password (optional, for private rooms)")
	bootstrap := flag.String("bootstrap", "", "additional bootstrap peers (comma-separated multiaddrs)")
	flag.Parse()

	fmt.Println(renderBanner())

	if *room == "" {
		printError("Error: -room is required")
		flag.Usage()
		os.Exit(1)
	}

	roomID := *room
	if *password != "" {
		const salt = "salt-v1"
		hash := sha256.Sum256([]byte(*room + *password + salt))
		roomID = hex.EncodeToString(hash[:])
		printInfo("Private room mode activated")
	}

	verifyHash := ""
	if *password != "" {
		h := sha256.Sum256([]byte(*room + *password))
		verifyHash = hex.EncodeToString(h[:])
	}

	printInfo("Initializing P2P node...")

	h, err := libp2p.New(
		libp2p.ListenAddrStrings(
			*listen,
			"/ip4/0.0.0.0/udp/0/quic",
			"/ip4/0.0.0.0/udp/0/quic-v1",
			"/ip6/::/tcp/0",
			"/ip6/::/udp/0/quic",
		),
		libp2p.NATPortMap(),
		libp2p.EnableNATService(),
		libp2p.EnableHolePunching(),
		libp2p.EnableAutoRelayWithStaticRelays([]peer.AddrInfo{}),
		libp2p.EnableRelayService(),
		libp2p.DefaultTransports,
		libp2p.DefaultSecurity,
		libp2p.DefaultMuxers,
	)
	if err != nil {
		panic(err)
	}
	defer h.Close()

	printSuccess("Node started • PeerID: " + h.ID().String()[:16] + "...")

	printInfo("Setting up DHT...")
	dhtNode, err := setupDHT(ctx, h)
	if err != nil {
		panic(err)
	}

	if err := bootstrapPeers(ctx, h, bootstrap); err != nil {
		printError(fmt.Sprintf("Bootstrap warning: %v", err))
	}

	animateLoading("Synchronizing with DHT network...", 3*time.Second)
	printSuccess("DHT synchronized")

	registry := NewPeerRegistry()

	notifee := &NetworkNotifiee{
		h:        h,
		registry: registry,
	}
	h.Network().Notify(notifee)

	rDiscovery := routing.NewRoutingDiscovery(dhtNode)
	go continuousPeerDiscovery(ctx, h, rDiscovery, roomID)

	if err := startChat(ctx, h, nick, roomID, registry, verifyHash); err != nil {
		panic(err)
	}
}

type NetworkNotifiee struct {
	h        host.Host
	registry *PeerRegistry
}

func (nn *NetworkNotifiee) Connected(n network.Network, conn network.Conn) {}

func (nn *NetworkNotifiee) Disconnected(n network.Network, conn network.Conn) {
	peerID := conn.RemotePeer()

	nn.registry.mu.RLock()
	nick, exists := nn.registry.peers[peerID]
	prompt := nn.registry.GetPrompt()
	nn.registry.mu.RUnlock()

	if exists && peerID != nn.h.ID() {
		nn.registry.Remove(peerID)
		fmt.Print("\r")
		renderLeaveMessage(nick)
		fmt.Print(prompt)
	}
}

func (nn *NetworkNotifiee) Listen(network.Network, multiaddr.Multiaddr)      {}
func (nn *NetworkNotifiee) ListenClose(network.Network, multiaddr.Multiaddr) {}

func setupDHT(ctx context.Context, h host.Host) (*dht.IpfsDHT, error) {
	dhtNode, err := dht.New(ctx, h,
		dht.Mode(dht.ModeAutoServer),
		dht.BootstrapPeers(parseBootstrapPeers()...),
	)
	if err != nil {
		return nil, err
	}

	if err = dhtNode.Bootstrap(ctx); err != nil {
		return nil, err
	}

	return dhtNode, nil
}

func parseBootstrapPeers() []peer.AddrInfo {
	var peers []peer.AddrInfo
	for _, addr := range defaultBootstrapPeers {
		maddr, err := multiaddr.NewMultiaddr(addr)
		if err != nil {
			continue
		}
		peerInfo, err := peer.AddrInfoFromP2pAddr(maddr)
		if err != nil {
			continue
		}
		peers = append(peers, *peerInfo)
	}
	return peers
}

func bootstrapPeers(ctx context.Context, h host.Host, customBootstrap *string) error {
	var bootstrapAddrs []string
	bootstrapAddrs = append(bootstrapAddrs, defaultBootstrapPeers...)

	if *customBootstrap != "" {
		bootstrapAddrs = append(bootstrapAddrs, strings.Split(*customBootstrap, ",")...)
	}

	printInfo(fmt.Sprintf("Connecting to %d bootstrap peers...", len(bootstrapAddrs)))

	var wg sync.WaitGroup
	connected := 0
	for _, addrStr := range bootstrapAddrs {
		maddr, err := multiaddr.NewMultiaddr(strings.TrimSpace(addrStr))
		if err != nil {
			continue
		}

		peerInfo, err := peer.AddrInfoFromP2pAddr(maddr)
		if err != nil {
			continue
		}

		wg.Add(1)
		go func(pi peer.AddrInfo) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			if err := h.Connect(ctx, pi); err == nil {
				connected++
			}
		}(*peerInfo)
	}
	wg.Wait()

	printSuccess(fmt.Sprintf("Connected to %d bootstrap peers", connected))
	return nil
}

func continuousPeerDiscovery(ctx context.Context, h host.Host, rd *routing.RoutingDiscovery, room string) {
	go func() {
		ticker := time.NewTicker(2 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				util.Advertise(ctx, rd, room)
			}
		}
	}()

	util.Advertise(ctx, rd, room)

	go func() {
		for i := 0; i < 10; i++ {
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
				discoverAndConnect(ctx, h, rd, room)
			}
		}
	}()

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			go discoverAndConnect(ctx, h, rd, room)
		}
	}
}

func discoverAndConnect(ctx context.Context, h host.Host, rd *routing.RoutingDiscovery, room string) {
	discoveryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	peers, err := util.FindPeers(discoveryCtx, rd, room)
	if err != nil {
		return
	}

	for _, peerInfo := range peers {
		if peerInfo.ID == h.ID() || len(peerInfo.Addrs) == 0 {
			continue
		}

		if h.Network().Connectedness(peerInfo.ID) == 1 {
			continue
		}

		go func(pi peer.AddrInfo) {
			connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			h.Connect(connectCtx, pi)
		}(peerInfo)
	}
}

func startChat(ctx context.Context, h host.Host, nick *string, room string, registry *PeerRegistry, verifyHash string) error {
	id := h.ID().ShortString()
	if *nick == "" {
		*nick = id[:8]
	}

	registry.SetSelf(h.ID(), *nick)

	ps, err := pubsub.NewGossipSub(ctx, h,
		pubsub.WithPeerExchange(true),
	)
	if err != nil {
		return err
	}

	topicName := "p2p-chat/" + room
	topic, err := ps.Join(topicName)
	if err != nil {
		return err
	}

	sub, err := topic.Subscribe()
	if err != nil {
		return err
	}

	printSuccess("Chat room ready! Nickname: " + *nick)
	printInfo("Type your message and press Enter")
	fmt.Println()

	time.Sleep(5 * time.Second)
	joinMsg := Message{
		Type:      "join",
		From:      h.ID().String(),
		Nickname:  *nick,
		Timestamp: time.Now().Unix(),
		MessageID: fmt.Sprintf("join-%s-%d", h.ID().String(), time.Now().UnixNano()),
	}
	broadcastMessage(ctx, topic, joinMsg)

	go func() {
		for i := 0; i < 5; i++ {
			time.Sleep(time.Duration(2+i) * time.Second)
			presenceReq := Message{
				Type:      "presence_request",
				From:      h.ID().String(),
				Nickname:  *nick,
				Timestamp: time.Now().Unix(),
				MessageID: fmt.Sprintf("preq-%s-%d", h.ID().String(), time.Now().UnixNano()),
			}
			broadcastMessage(ctx, topic, presenceReq)
		}
	}()

	prompt := registry.GetPrompt()

	go func() {
		for {
			msg, err := sub.Next(ctx)
			if err != nil {
				return
			}

			var chatMsg Message
			if err := json.Unmarshal(msg.Data, &chatMsg); err != nil {
				continue
			}

			if chatMsg.MessageID != "" && registry.HasSeenMessage(chatMsg.MessageID) {
				continue
			}

			peerID, err := peer.Decode(chatMsg.From)
			if err != nil {
				continue
			}

			switch chatMsg.Type {
			case "presence_ack":
				isNew := registry.IsNewPeer(peerID)
				registry.Add(peerID, chatMsg.Nickname)
				if isNew {
					fmt.Print("\r")
					renderJoinMessage(chatMsg.Nickname)
					fmt.Print(prompt)
				}

			case "join":
				isNew := registry.IsNewPeer(peerID)
				registry.Add(peerID, chatMsg.Nickname)

				if isNew {
					fmt.Print("\r")
					renderJoinMessage(chatMsg.Nickname)
					fmt.Print(prompt)
				}

				if chatMsg.From != h.ID().String() {
					presenceMsg := Message{
						Type:      "presence_ack",
						From:      h.ID().String(),
						Nickname:  *nick,
						Content:   "ack",
						Timestamp: time.Now().Unix(),
						MessageID: fmt.Sprintf("ack-%d", time.Now().UnixNano()),
					}
					broadcastMessage(ctx, topic, presenceMsg)
				}

			case "leave":
				registry.Remove(peerID)
				fmt.Print("\r")
				renderLeaveMessage(chatMsg.Nickname)
				fmt.Print(prompt)

			case "presence_request":
				go func() {
					delay := 100 + int(peerID[len(peerID)-1])%200
					time.Sleep(time.Duration(delay) * time.Millisecond)
					presenceResp := Message{
						Type:      "presence_response",
						From:      h.ID().String(),
						Nickname:  *nick,
						Timestamp: time.Now().Unix(),
						MessageID: fmt.Sprintf("pres-%s-%d", h.ID().String(), time.Now().UnixNano()),
					}
					broadcastMessage(ctx, topic, presenceResp)
				}()

			case "presence_response":
				isNew := registry.IsNewPeer(peerID)
				registry.Add(peerID, chatMsg.Nickname)

				if isNew {
					fmt.Print("\r")
					renderJoinMessage(chatMsg.Nickname)
					fmt.Print(prompt)
				}

			case "chat":
				registry.Add(peerID, chatMsg.Nickname)
				fmt.Print("\r")

				colorIdx := registry.GetUserColorIndex(chatMsg.Nickname)
				isSelf := (chatMsg.From == h.ID().String())
				renderChatMessage(chatMsg.Nickname, chatMsg.Content, chatMsg.Timestamp, colorIdx, isSelf)

				fmt.Print(prompt)
			}
		}
	}()

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print(prompt)
	for scanner.Scan() {
		text := scanner.Text()
		if strings.TrimSpace(text) == "" {
			fmt.Print(prompt)
			continue
		}

		if strings.HasPrefix(text, "/") {
			handleCommand(h, registry, text)
			fmt.Print(prompt)
			continue
		}

		chatMsg := Message{
			Type:      "chat",
			From:      h.ID().String(),
			Nickname:  *nick,
			Content:   text,
			Timestamp: time.Now().Unix(),
			MessageID: fmt.Sprintf("chat-%s-%d", h.ID().String(), time.Now().UnixNano()),
		}

		registry.HasSeenMessage(chatMsg.MessageID)

		if err := broadcastMessage(ctx, topic, chatMsg); err != nil {
			fmt.Print("\r")
			printError("Send error: " + err.Error())
			fmt.Print(prompt)
		}
	}

	leaveMsg := Message{
		Type:      "leave",
		From:      h.ID().String(),
		Nickname:  *nick,
		Timestamp: time.Now().Unix(),
		MessageID: fmt.Sprintf("leave-%s-%d", h.ID().String(), time.Now().UnixNano()),
	}
	broadcastMessage(ctx, topic, leaveMsg)

	return scanner.Err()
}

func broadcastMessage(ctx context.Context, topic *pubsub.Topic, msg Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	ctxPub, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return topic.Publish(ctxPub, data)
}

func handleCommand(h host.Host, registry *PeerRegistry, cmd string) {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return
	}

	switch parts[0] {
	case "/peers":
		renderPeerList(h, registry)
	case "/help":
		renderHelp()
	default:
		printError("Unknown command: " + parts[0] + " (type /help)")
	}
}
