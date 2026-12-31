package tracker

import (
	"crypto/sha1"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"simpletorrent/internal/bencode"
	"simpletorrent/internal/torrent"
	"strconv"
)

var PEER_ID = [20]byte([]byte("-ES1001-123456789012"))


func getBencodedFilesList(metaInfo *torrent.MetaInfo) []bencode.Value {
	files := bencode.List {
		Value: make([]bencode.Value, 0, len(metaInfo.Info.Files)),
	}

	for _, file := range metaInfo.Info.Files {
		fileDict := bencode.Dict {
            Value: make(map[string]bencode.Value),
        }

		fileDict.Value["length"] = bencode.Integer {
			Value: file.Length,
		}

		path := bencode.List {
			Value: make([]bencode.Value, 0, len(file.Path)),
		}

		for _, component := range file.Path {
			path.Value = append(path.Value, bencode.String{
				Value: component,
			})
		}

		fileDict.Value["path"] = path

		if file.MD5Sum != nil {
			fileDict.Value["md5sum"] = bencode.String{
				Value: *file.MD5Sum,
			}
		}
	}

	return files.Value
}

func getBencodedInfo(metaInfo torrent.MetaInfo) []byte {
	bencodedInfo := bencode.Dict{
		Value: map[string]bencode.Value{},
	}
	bencodedInfo.Value["name"] = bencode.String{Value: metaInfo.Info.Name} 
	bencodedInfo.Value["piece length"] = bencode.Integer{Value: metaInfo.Info.PieceLength}
	bencodedInfo.Value["pieces"] = bencode.String{Value: metaInfo.Info.Pieces}
	if metaInfo.Info.Length != nil {
		bencodedInfo.Value["length"] = bencode.Integer{Value: *metaInfo.Info.Length}
	}
	if metaInfo.Info.Files != nil {
		bencodedInfo.Value["files"] = bencode.List{
			Value: getBencodedFilesList(&metaInfo),
		}
	}

	if metaInfo.Info.Private != nil {
		bencodedInfo.Value["private"] = bencode.Integer{
			Value: *metaInfo.Info.Private,
		}
	}

	if metaInfo.Info.MD5Sum != nil {
		bencodedInfo.Value["md5sum"] = bencode.String {
			Value: *metaInfo.Info.MD5Sum,
		}
	}

	return bencode.EncodeValue(bencodedInfo)
}

func GetPeerList(metaInfo torrent.MetaInfo) (*TrackerPeerList, error) {

	bencodedInfo := getBencodedInfo(metaInfo)

	requestBody := GetPeerListRequest{
		InfoHash: sha1.Sum(bencodedInfo),
		PeerId: PEER_ID,
		Port: 6884,
		Uploaded: 0,
		Downloaded: 0,
		Left: uint64(*metaInfo.Info.Length),
		Compact: true,
	}

	params := url.Values{}

	params.Add("info_hash", string(requestBody.InfoHash[:]))
	params.Add("peer_id", string(requestBody.PeerId[:]))
	params.Add("port", strconv.Itoa(requestBody.Port))
	params.Add("uploaded", strconv.FormatUint((requestBody.Uploaded), 10))
	params.Add("downloaded", strconv.FormatUint((requestBody.Downloaded), 10))
	params.Add("left", strconv.FormatUint(requestBody.Left, 10))
	params.Add("compact", strconv.Itoa(map[bool]int{true: 1, false: 0}[requestBody.Compact]))

	trackerUrl := metaInfo.Announce + "?" + params.Encode()
	resp, err := http.Get(trackerUrl)

	if err != nil {
		return nil, fmt.Errorf("Error while retrieving peer list: %s", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Error while reading peer list: %s", err)
	}

	decodedBody, _, err := bencode.DecodeValue(body)

	if err != nil {
		return nil, fmt.Errorf("Error: %s", err)
	}

	var trackerPeerList TrackerPeerList	

	err = bencode.Unmarshal(decodedBody, &trackerPeerList)
	
	if err != nil {
		return nil, fmt.Errorf("Error while unmarshaling tracker peer list: %s", err)
	}

	trackerPeerList.InfoHash = requestBody.InfoHash	
	return &trackerPeerList, nil
}