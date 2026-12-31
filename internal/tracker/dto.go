package tracker

import (
	"encoding/binary"
	"errors"
	"net/netip"
	"simpletorrent/internal/bencode"
)

type GetPeerListRequest struct {
	InfoHash [20]byte
	PeerId   [20]byte

	Port int

	Uploaded   uint64
	Downloaded uint64
	Left       uint64
	Compact    bool
}

type TrackerPeerList struct {
	InfoHash		[20]byte
	FailureReason	*string	`bencode:"failure reason"`
	Interval		*int64	`bencode:"interval"`
	Peers			Peers	`bencode:"peers"`
}

type Peer struct {
	PeerId		*string	`bencode:"peer id"`
	Ip			string	`bencode:"ip"`
	Port		int64	`bencode:"port"`
}

type Peers []Peer

func (p *Peers) UnmarshalBencode(v bencode.Value) (bool, error) {
	s, ok := v.(bencode.String)
	if !ok {
		return false, nil
	}

	ipPortBytes := []byte(s.Value)
	if len(ipPortBytes) % 6 != 0 {
		return true, errors.New("Compact format requires exactly 6 bytes per peer")
	}

	peers := make(Peers, 0, len(ipPortBytes)/6)
	for i := 0; i < len(ipPortBytes); i+=6 {
		peers = append(peers, Peer{
			Ip:		netip.AddrFrom4([4]byte(ipPortBytes[i:i+4])).String(),
			Port:	int64(binary.BigEndian.Uint16(ipPortBytes[i+4:i+6])),
		})
	}
	*p = peers
	return true, nil
}
