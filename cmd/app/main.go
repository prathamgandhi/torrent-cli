package main

import (
	"fmt"
	"simpletorrent/internal/bencode"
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
	}

	var trackerPeerList *tracker.TrackerPeerList
	trackerPeerList, err = tracker.GetPeerList(*metaTorrentInfo)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(*trackerPeerList)
	// fmt.Println(bencode.Describe(parsed))
}
