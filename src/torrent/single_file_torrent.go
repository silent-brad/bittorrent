package torrent

import "github.com/silent-brad/bittorrent/src/piece"

// Single file torrent structures
type (
	singleFileTorrentFile struct {
		announce string
		info     singleFileInfo
	}

	singleFileInfo struct {
		length      int
		name        string
		pieceLength int
		piece.Pieces
	}
)

func (t singleFileTorrentFile) GetName() string {
	return t.info.name
}

func (t singleFileTorrentFile) GetAnnounce() string {
	return t.announce
}

func (t singleFileTorrentFile) GetLength() int {
	return t.info.length
}

func (t singleFileTorrentFile) GetPieces() piece.Pieces {
	return t.info.Pieces
}

func (t singleFileTorrentFile) GetPieceLength() int {
	return t.info.pieceLength
}
