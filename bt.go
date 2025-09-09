package main

import (
	"fmt"
	"os"

	"github.com/silent-brad/bittorrent/internal/torrent"
)

func main() {
	torrentName := os.Args[1]
	torrent.Download(fmt.Sprintf("./test-torrents/%s.torrent", torrentName))
}
