package torrent

import (
	"log"
	"os"
	"path/filepath"

	"github.com/silent-brad/bittorrent/src/bencoding"
	"github.com/silent-brad/bittorrent/src/p2p"
	"github.com/silent-brad/bittorrent/src/piece"
	"github.com/silent-brad/bittorrent/src/tracker"
	"github.com/silent-brad/bittorrent/src/utility"
)

func validateTorrentFilename(filename string) {
	file, err := os.Stat(filename)

	if os.IsNotExist(err) {
		err = &fileError{filename, "does not exist"}
	} else if file.IsDir() {
		err = &fileError{filename, "points to a directory"}
	} else if filepath.Ext(filename) != ".torrent" {
		err = &fileError{filename, "is not a .torrent file"}
	}

	utility.Check(err)
}

func readFileContents(filename string) string {
	data, err := os.ReadFile(filename)
	utility.Check(err)
	return string(data)
}

func parseTorrentFile(torrentMetadata bencoding.TDict) (TorrentFile, bool) {
	announce, info := bencoding.ToString(torrentMetadata[announce]).Value(),
		bencoding.ToDict(torrentMetadata[info])

	name, pieceLength, pieces := bencoding.ToString(info[name]).Value(),
		bencoding.ToInt(info[pieceLength]).Value(),
		piece.CreatePieces(bencoding.ToString(info[pieces]).Value())

	isSingle := info["files"] == nil

	return singleFileTorrentFile{
		announce,
		singleFileInfo{
			length:      bencoding.ToInt(info[length]).Value(),
			name:        name,
			pieceLength: pieceLength,
			Pieces:      pieces,
		},
	}, isSingle
}

func Download(torrentFilename string) {
	validateTorrentFilename(torrentFilename)

	fileContents := readFileContents(torrentFilename)

	torrentMetadata := bencoding.ToDict(bencoding.Decode(fileContents))

	torrentFile, isSingle := parseTorrentFile(torrentMetadata)

	peers, infoHash, peerID := tracker.RequestTracker(
		torrentFile.GetAnnounce(),
		torrentMetadata[info].Encode(),
		torrentFile.GetLength(),
	)

	torrent := p2p.Torrent{
		Peers:       peers,
		InfoHash:    infoHash,
		PeerID:      peerID,
		Pieces:      torrentFile.GetPieces(),
		PieceLength: torrentFile.GetPieceLength(),
		Length:      torrentFile.GetLength(),
	}

	buf := torrent.Download()

	if isSingle {
		err := os.WriteFile(torrentFile.GetName(), buf, 0644)
		if err != nil {
			log.Fatalf("failed to download file to %s due to reason %v", torrentFile.GetName(), err)
		}
	}
}
