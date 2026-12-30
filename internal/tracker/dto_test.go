package tracker


import (
	"testing"

	"simpletorrent/internal/bencode" // use your import path
)

func str(s string) bencode.String { return bencode.String{Value: s} }

func decode(peers bencode.Value) (TrackerPeerList, error) {
	var got TrackerPeerList
	err := bencode.Unmarshal(bencode.Dict{Value: map[string]bencode.Value{
		"peers": peers,
	}}, &got)
	return got, err
}

func TestCompactPeers(t *testing.T) {
	got, err := decode(str("\xc0\xa8\x01\x01\x1a\xe1\x0a\x00\x00\x02\x00\x50"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Peers) != 2 {
		t.Fatalf("got %d peers, want 2", len(got.Peers))
	}
	if p := got.Peers[0]; p.Ip != "192.168.1.1" || p.Port != 6881 {
		t.Errorf("peer 0: got %s:%d", p.Ip, p.Port)
	}
	if p := got.Peers[1]; p.Ip != "10.0.0.2" || p.Port != 80 {
		t.Errorf("peer 1: got %s:%d", p.Ip, p.Port)
	}
}

func TestDictPeers(t *testing.T) {
	got, err := decode(bencode.List{Value: []bencode.Value{
		bencode.Dict{Value: map[string]bencode.Value{
			"peer id": str("abc"),
			"ip":      str("192.168.1.1"),
			"port":    bencode.Integer{Value: 6881},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Peers) != 1 {
		t.Fatalf("got %d peers, want 1", len(got.Peers))
	}
	p := got.Peers[0]
	if p.Ip != "192.168.1.1" || p.Port != 6881 {
		t.Errorf("got %s:%d", p.Ip, p.Port)
	}
	if p.PeerId == nil || *p.PeerId != "abc" {
		t.Errorf("wrong peer id: %v", p.PeerId)
	}
}

func TestBadCompactLength(t *testing.T) {
	if _, err := decode(str("12345")); err == nil {
		t.Error("expected an error for 5 bytes")
	}
}
