package torrent

import (
	"crypto/sha1"
	"fmt"
	"io"

	// "encoding/json"
	"net/http"
	"net/url"
	"os"
	"simpletorrent/internal/bencode"
	// "strconv"
)

// type MetaInfo struct {
// 	Announce bencode.String
// 	AnnounceList bencode.List
// 	Comment bencode.String
// 	CreatedBy string
// 	CreationDate string
// 	Info string
// } 

type MetaInfo struct {
	Announce string

	InfoHash [20]byte
	PeerId   [20]byte

	Port int

	Uploaded   uint64
	Downloaded uint64
	Left       uint64
	Compact    bool
}

func readRemoteFile(fpath string) ([]byte, error) {
	resp, err := http.Get(fpath)
	if err != nil {
		return nil, fmt.Errorf("Error while attempting to download remote file: %s", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	// Fail to download in case the size of the torrentFile exceeds 10MB
	const maxSize = 10 * 1024 * 1024 // 10 MB

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))

	if err != nil {
		return nil, fmt.Errorf("Error while reading the remote file stream: %s", err)
	}

	if len(data) > maxSize {
		return nil, fmt.Errorf("Torrent file size exceeds the maximum pre-defined size of %d", maxSize)
	}
	return data, err
}

func Open(fpath string) (*MetaInfo, error) {

	u, err := url.Parse(fpath)
	if err != nil {
		return nil, err
	}

	var fileBytes []byte

	if u.Scheme == "http" || u.Scheme == "https" {
		fileBytes, err = readRemoteFile(fpath)
	} else {
		fileBytes, err = os.ReadFile(fpath)
		fmt.Println("Using the local path!")
	}

	if err != nil {
		return nil, fmt.Errorf("Failed to read the torrent file: %s", err.Error())
	}

	parsed, _, err := bencode.DecodeValue(fileBytes)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse the torrent file: %s", err.Error())
	}

	tFileDict, ok := parsed.(bencode.Dict)
	if !ok {
		return nil, fmt.Errorf("Invalid message type, expected Dict found: %#v", tFileDict)
	}

	info, err := tFileDict.Dict("info")
	if err != nil {
		return nil, err
	}

	length, err := info.Integer("length")
	if err != nil {
		return nil, err
	}

	announce, err := tFileDict.String("announce")
	if err != nil {
		return nil, err
	}

	return &MetaInfo{
		Announce:   *announce,
		InfoHash:   sha1.Sum(bencode.EncodeValue(info)),
		PeerId:     [20]byte([]byte("-ES1001-123456789012")),
		Uploaded:   0,
		Downloaded: 0,
		Left:       uint64(*length),
		Compact:    true,
	}, nil
}

// func Read(fpath string) {
// 	fileBytes, err := os.ReadFile(fpath)
// 	if err != nil {
// 		panic("Failed to read the torrent file: " + err.Error())
// 	}
// 	parsedTorrentFile, _, err := bencode.DecodeValue(fileBytes)
// 	if err != nil {
// 		panic("Failed to parse the torrent file: " + err.Error())
// 	}
// 	torrentFileDict, ok := parsedTorrentFile.(bencode.Dict)
// 	if !ok {
// 		panic("Invalid message type")
// 	}
// 	lengthValue := torrentFileDict.Value["info"].(bencode.Dict).Value["length"].(bencode.Integer).Value
// 	tFile := TorrentFile{
// 		announce: torrentFileDict.Value["announce"].(bencode.String).Value,
// 		infoHash: sha1.Sum(bencode.EncodeValue(torrentFileDict.Value["info"])),
// 		peerId: [20]byte([]byte("-ES1001-123456789012")),
// 		port: 6884,
// 		uploaded: 0,
// 		downloaded: 0,
// 		left: uint64(lengthValue),
// 		compact: true,
// 	}

// 	params := url.Values{}
// 	params.Add("info_hash", string(tFile.infoHash[:]))
// 	params.Add("peer_id", string(tFile.peerId[:]))
// 	params.Add("port", strconv.Itoa(tFile.port))
// 	params.Add("uploaded", "0")
// 	params.Add("downloaded", "0")
// 	params.Add("left", strconv.FormatUint(tFile.left, 10))
// 	params.Add("compact", "1")

// 	trackerURL := tFile.announce + "?" + params.Encode()
// 	resp, err := http.Get(trackerURL)
// 	if err != nil {
// 		// handle error
// 	}
// 	defer resp.Body.Close()

// 	body, err := io.ReadAll(resp.Body)
// 	if err != nil {
// 		// handle error
// 	}
// 	decodedBody, _, err := bencode.DecodeValue(body)
// 	if err != nil {
// 		fmt.Println("Error: ", err)
// 	}
// 	// fmt.Println("Printing it raw")
// 	// fmt.Println(bencode.Describe(decodedBody))
// 	b, err := json.MarshalIndent(bencode.Describe(decodedBody), "", "  ")
// 	if err != nil {
// 		fmt.Println("Error: ", err)
// 	}
// 	// fmt.Println("Pretty printing it")
// 	fmt.Println(string(b))
// }
