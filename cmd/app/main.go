package main

import (
	"fmt"
	"net"
	"simpletorrent/internal/bencode"
	"simpletorrent/internal/peer"
	"simpletorrent/internal/torrent"
	"simpletorrent/internal/tracker"
)

func keysOf(d map[string]bencode.Value) []string {
	keys := make([]string, 0, len(d))
	for k := range d {
		keys = append(keys, k)
	}
	return keys
}

func main() {
	// link: https://releases.ubuntu.com/26.04/ubuntu-26.04-desktop-amd64.iso.torrent
	metaTorrentInfo, err := torrent.Open("ubuntu-26.04-desktop-amd64.iso.torrent")
	if err != nil {
		fmt.Println(err)
		return
	}

	var trackerPeerList *tracker.TrackerPeerList
	trackerPeerList, err = tracker.GetPeerList(*metaTorrentInfo)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(*trackerPeerList)

	if (*trackerPeerList).FailureReason != nil {
		fmt.Println("There was a failure retrieving the peer list: ", *(*trackerPeerList).FailureReason)
	}

	for _, v := range (*trackerPeerList).Peers {
		ip := net.ParseIP(v.Ip)
		if ip == nil {
			fmt.Println("Invalid IP address: ", v.Ip)
			continue
		}
		p, err := peer.NewPeer(
			ip,
			uint16(v.Port),
			trackerPeerList.InfoHash,
		)
		if err != nil {
			fmt.Println("Error while creating a new peer: ", err)
			continue
		}
		fmt.Printf("Created a new peer! %#v", *p)
	}
	// fmt.Println(bencode.Describe(parsed))
}
