package tracker

type GetPeerListRequest struct {
	InfoHash [20]byte
	PeerId   [20]byte

	Port int

	Uploaded   uint64
	Downloaded uint64
	Left       uint64
	Compact    bool
}

type GetPeerListResponse struct {

}
