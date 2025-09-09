package p2p

import (
	"log"
	"runtime"
	"time"

	"github.com/silent-brad/bittorrent/src/client"
	"github.com/silent-brad/bittorrent/src/piece"
	"github.com/silent-brad/bittorrent/src/tracker"
)

const maxBlockSize = 16384

type Torrent struct {
	Peers       []tracker.Peer
	InfoHash    string
	PeerID      string
	Pieces      piece.Pieces
	PieceLength int
	Length      int
}

type pieceResult struct {
	index int
	buf   []byte
}

func downloadPiece(c *client.Client, work *pieceWork) ([]byte, error) {
	log.Print("trying to download piece ", work.index)
	progress := pieceProgress{
		index:  work.index,
		client: c,
		buf:    make([]byte, work.length),
	}

	_ = c.Conn.Conn.SetDeadline(time.Now().Add(30 * time.Second))
	defer func() {
		_ = c.Conn.Conn.SetDeadline(time.Time{})
	}()

	for progress.downloaded < work.length {
		if !progress.client.Choked {
			blockSize := maxBlockSize

			if blockSize > (work.length - progress.requested) {
				blockSize = work.length - progress.requested
			}

			err := c.SendRequest(work.index, progress.requested, blockSize)
			if err != nil {
				return nil, err
			}

			progress.requested += blockSize
		}

		err := progress.read()
		if err != nil {
			return nil, err
		}
	}

	return progress.buf, nil
}

func (t *Torrent) startPeerDownload(peer tracker.Peer, workQueue chan *pieceWork, results chan *pieceResult) {
	log.Print("starting peer download for ", peer.Address())
	c, err := client.New(peer, t.InfoHash, t.PeerID)
	if err != nil {
		log.Println(err.Error())
		return
	}
	defer func() {
		if c.Conn != nil {
			_ = c.Conn.Conn.Close()
		}
	}()

	_ = c.SendInterested()

	for work := range workQueue {
		log.Printf("downloading piece %d\n", work.index)
		if !c.Bitfield.HasPiece(work.index) {
			workQueue <- work
			continue
		}

		buf, err := downloadPiece(c, work)
		if err != nil {
			log.Print("failed to download piece ", err.Error())
			workQueue <- work
			continue
		}

		err = work.checkIntegrity(buf)
		if err != nil {
			log.Print(err.Error())
			workQueue <- work
			continue
		}

		_ = c.SendHave(work.index)
		results <- &pieceResult{work.index, buf}
	}
}

func (t *Torrent) calculatePieceBounds(pos int) (int, int) {
	begin := pos * t.PieceLength
	end := min(begin+t.PieceLength, t.Length)
	return begin, end
}

func (t *Torrent) calculatePieceSize(pos int) int {
	begin, end := t.calculatePieceBounds(pos)
	return end - begin
}

func (t *Torrent) Download() []byte {
	log.Println("starting torrent download")

	workQueue := make(chan *pieceWork, len(t.Pieces))

	results := make(chan *pieceResult)

	for i, hash := range t.Pieces {
		length := t.calculatePieceSize(i)
		workQueue <- &pieceWork{i, hash, length}
	}

	log.Printf("work queue is %v\n", workQueue)

	for _, peer := range t.Peers {
		go t.startPeerDownload(peer, workQueue, results)
	}

	buf := make([]byte, t.Length)
	donePieces := 0
	for donePieces < len(t.Pieces) {
		res := <-results
		begin, end := t.calculatePieceBounds(res.index)
		copy(buf[begin:end], res.buf)
		donePieces++

		percent := float64(donePieces) / float64(len(t.Pieces)) * 100
		numWorkers := runtime.NumGoroutine() - 1 // exclude main thread
		log.Printf("(%0.2f%%) Downloaded piece %d from %d peers", percent, res.index, numWorkers)
	}

	close(workQueue)

	return buf
}
