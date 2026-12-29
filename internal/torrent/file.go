package torrent

import (
	// "crypto/sha1"
	"fmt"
	"io"

	// "encoding/json"
	"net/http"
	"net/url"
	"os"
	"simpletorrent/internal/bencode"
	// "strconv"
)

type MetaInfo struct {
	Announce 		string 			`bencode:"announce"`
	AnnounceList 	*[][]string 		`bencode:"announce-list"`
	Comment 		*string 		`bencode:"comment"`
	CreatedBy 		*string 			`bencode:"created by"`
	CreationDate 	*int64			`bencode:"creation date"`
	Encoding		*string			`bencode:"encoding"`
	Info 			Info 			`bencode:"info"`
} 

type Info struct {
	Name		string	`bencode:"name"`
	PieceLength	int64	`bencode:"piece length"`
	Pieces		string	`bencode:"pieces"`
	Length		*int64	`bencode:"length"`
	Files		[]File	`bencode:"files"`
	Private		*int64	`bencode:"private"`
	MD5Sum		*string	`bencode:"md5sum"`
}

type File struct {
	Length		int64		`bencode:"length"`
	Path		[]string	`bencode:"path"`
	MD5Sum		*string		`bencode:"md5sum"`
}
// type MetaInfo struct {
// 	Announce string

// 	InfoHash [20]byte
// 	PeerId   [20]byte

// 	Port int

// 	Uploaded   uint64
// 	Downloaded uint64
// 	Left       uint64
// 	Compact    bool
// }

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

	metaInfo := MetaInfo{}
	err = bencode.Unmarshal(parsed, &metaInfo)

	if err != nil {
		return nil, err
	}

	err = validate(metaInfo)
	if err != nil {
		return nil, err
	}

	return &metaInfo, nil
}

func validate(metaInfo MetaInfo) error {
	if (metaInfo.Info.Length != nil && metaInfo.Info.Files != nil) || (metaInfo.Info.Length == nil && metaInfo.Info.Files == nil) {
		return fmt.Errorf("The length and files fields in the info dictionary are supposed to be mutually exclusive. Found length=%d and files=%#v", *metaInfo.Info.Length, metaInfo.Info.Files)
	}
	return nil
}
