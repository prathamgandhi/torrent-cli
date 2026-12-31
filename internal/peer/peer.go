package peer

import (
	"fmt"
	"net"
	"simpletorrent/internal/peer/transport"
	"simpletorrent/internal/tracker"
)


type Peer struct {
	Conn		net.Conn

	IP			net.IP
	Port		uint16
	PeerId		[20]byte

	InfoHash	[20]byte
}

func NewPeer(ip net.IP, port uint16, infoHash [20]byte) (*Peer, error) {
	conn, err := transport.Connect(ip, port)
	if err != nil {
		return nil, err
	}

	peer := Peer{
		Conn: conn,
		IP: ip,
		Port: port,
		InfoHash: infoHash,
	}

	err = peer.Handshake()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("Error while sending handshake msg to peer %s: %s", peer.IP, err)
	}

	// go peer.Listen()
	return &peer, nil
}

func (p *Peer) Handshake() error {
	// <protocol string length><protocol string><reserved><info_hash><peer_id>
	PROTOCOL_STRING := []byte("BitTorrent protocol")
	PROTOCOL_STRING_LENGTH := byte(len(PROTOCOL_STRING))
	RESERVED_BYTES := make([]byte, 8)
	INFO_HASH := p.InfoHash
	handshakeMsg := make([]byte, 0)
	handshakeMsg = append(handshakeMsg, PROTOCOL_STRING_LENGTH)
	handshakeMsg = append(handshakeMsg, PROTOCOL_STRING...)
	handshakeMsg = append(handshakeMsg, RESERVED_BYTES...)
	handshakeMsg = append(handshakeMsg, INFO_HASH[:]...)
	handshakeMsg = append(handshakeMsg, tracker.PEER_ID[:]...)

	if len(handshakeMsg) != 68 {
		panic("Handshake message length should be 68")
	}

	err := transport.WriteAll(p.Conn, handshakeMsg)
	if err != nil {
		return err
	}

	fmt.Println("Written handshake message successfully")
	var i_pstrlen [1]byte
	err = transport.ReadAll(p.Conn, i_pstrlen[:])
	if err != nil {
		return err
	}
	if i_pstrlen[0] != PROTOCOL_STRING_LENGTH {
		return fmt.Errorf("Incoming handshake protocol length %d does not match expected %d", int(i_pstrlen[0]) ,int(PROTOCOL_STRING_LENGTH))	
	}

	var i_pstr [19]byte
	err = transport.ReadAll(p.Conn, i_pstr[:])
	if err != nil {
		return err
	}
	if i_pstr != [19]byte(PROTOCOL_STRING) {
		return fmt.Errorf("Incoming handshake protocol %s does not match expected %s", string(i_pstr[:]), string(PROTOCOL_STRING))
	}

	var i_reservedBytes [8]byte
	err = transport.ReadAll(p.Conn, i_reservedBytes[:])
	if err != nil {
		return err
	}

	var i_infoHash [20]byte
	err = transport.ReadAll(p.Conn, i_infoHash[:])
	if err != nil {
		return err
	}
	if i_infoHash != INFO_HASH {
		return fmt.Errorf("Incoming handshake message's info hash %v does not match the expected info hash %v", i_infoHash, INFO_HASH)
	}

	var i_peerId [20]byte
	err = transport.ReadAll(p.Conn, i_peerId[:])
	if err != nil {
		return err
	}
	p.PeerId = i_peerId

	return nil
}

// func (p Peer) Listen() error {
// 	defer p.Conn.Close()

// 	for {
// 		msg, err := p.ReadMessage()
// 		if err != nil {
// 			return  fmt.Errorf("Peer disconnected: %s", err)
// 		}
// 		p.HandleMessage(msg)
// 	}
// }

// func (p Peer) ReadMessage() {

// }