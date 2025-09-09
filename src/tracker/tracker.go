package tracker

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/silent-brad/bittorrent/src/bencoding"
	"github.com/silent-brad/bittorrent/src/utility"
)

type Response struct {
	failureReason  string
	warningMessage string
	interval       int
	minInterval    int
	trackerID      string
	complete       int
	incomplete     int
	peers          []Peer
}

func generatePeerID() string {
	peerID := make([]string, 20)
	for i := range peerID {
		isDigitOrLetter := utility.RandomInt(0, 2)
		switch isDigitOrLetter {
		case 0:
			peerID[i] = strconv.Itoa(utility.RandomInt(0, 10))
		case 1:
			peerID[i] = string(utility.RandomChar())
		default:
			utility.Check(errors.New("invalid randomly generated integer"))
		}
	}

	return strings.Join(peerID, "")
}

func parsePeersBinary(peersBinary string) []Peer {
	const peerSize = 6
	if len(peersBinary)%peerSize != 0 {
		utility.Check(errors.New(fmt.Sprintf("invalid peers string; length must be a multiple of %d", peerSize)))
	}

	peers := make([]Peer, 0)
	for i := 0; i < len(peersBinary)/peerSize; i += peerSize {
		ip, port := peersBinary[i:i+4], peersBinary[i+4:i+6]
		peer := Peer{
			net.IP(ip),
			binary.BigEndian.Uint16([]byte(port)),
		}
		peers = append(peers, peer)
	}
	return peers
}

func parseTrackerResponse(metadata bencoding.TDict) *Response {
	return &Response{
		bencoding.ToString(metadata["failure reason"]).Value(),
		bencoding.ToString(metadata["warning message"]).Value(),
		bencoding.ToInt(metadata["interval"]).Value(),
		bencoding.ToInt(metadata["min interval"]).Value(),
		bencoding.ToString(metadata["tracker id"]).Value(),
		bencoding.ToInt(metadata["complete"]).Value(),
		bencoding.ToInt(metadata["incomplete"]).Value(),
		parsePeersBinary(bencoding.ToString(metadata["peers"]).Value()),
	}
}

func buildTrackerURLParameters(infoHash, peerID string, port, length int) *utility.QueryParameters {
	return &utility.QueryParameters{
		"info_hash":  infoHash,
		"peer_id":    peerID,
		"port":       strconv.Itoa(port),
		"uploaded":   "0",
		"downloaded": "0",
		"left":       strconv.Itoa(length),
		"compact":    "1",
	}
}

func queryTracker(trackerURL, infoHash, peerID string, length int) *http.Response {
	var resp *http.Response
	for port := 6881; port <= 6889; port++ {
		parameters := buildTrackerURLParameters(infoHash, peerID, port, length)
		resp = utility.GET(trackerURL, parameters)

		if resp.StatusCode == 200 {
			break
		}
	}

	return resp
}

func RequestTracker(trackerURL, info string, length int) ([]Peer, string, string) {
	infoHash := string(utility.GenerateSHA1Hash(info).Sum(nil))
	var peerID string
	var resp *http.Response
	defer func() {
		if resp != nil {
			_ = resp.Body.Close()
		}
	}()

	try := 0
	for resp == nil && try < 3 {
		if try != 0 {
			time.Sleep(10 * time.Second)
		}
		peerID = generatePeerID()
		resp = queryTracker(trackerURL, infoHash, peerID, length)
		try++
	}

	if resp == nil {
		utility.Check(errors.New("cannot connect to tracker; unable to get response from announce url"))
	}

	body, err := io.ReadAll(resp.Body)
	utility.Check(err)

	trackerResponseMetadata := bencoding.ToDict(bencoding.Decode(string(body)))

	trackerResponse := parseTrackerResponse(trackerResponseMetadata)

	if trackerResponse.failureReason != "" {
		utility.Check(fmt.Errorf("tracker failed with reason %s", trackerResponse.failureReason))
	} else if len(trackerResponse.peers) == 0 {
		utility.Check(errors.New("no peers were provided by the tracker"))
	}

	return trackerResponse.peers, infoHash, peerID
}
