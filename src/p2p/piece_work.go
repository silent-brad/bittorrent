package p2p

import (
	"bytes"
	"fmt"

	"github.com/silent-brad/bittorrent/src/utility"
)

type pieceWork struct {
	index  int
	hash   [20]byte
	length int
}

func (pw *pieceWork) checkIntegrity(piece []byte) error {
	pieceHash := utility.GenerateSHA1Hash(string(piece)).Sum(nil)
	if bytes.Equal(pw.hash[:], pieceHash) {
		return fmt.Errorf("SHA1 hash of downloaded piece is not the same as the original piece SHA1 hash")
	}
	return nil
}
