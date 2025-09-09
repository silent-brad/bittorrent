package client

import (
	"fmt"
	"log"

	"github.com/silent-brad/bittorrent/src/bitfield"
	"github.com/silent-brad/bittorrent/src/connection"
	"github.com/silent-brad/bittorrent/src/handshake"
	"github.com/silent-brad/bittorrent/src/message"
	"github.com/silent-brad/bittorrent/src/tracker"
	"github.com/silent-brad/bittorrent/src/utility"
)

// Client connection to a peer
// Choked refers to whether the peer is choked
type Client struct {
	Conn *connection.Connection
	tracker.Peer
	Choked bool
	bitfield.Bitfield
	InfoHash string
	PeerID   string
}

func receiveBitfield(conn *connection.Connection) (bitfield.Bitfield, error) {
	msg, err := message.Read(conn)
	if err != nil {
		return nil, err
	}

	if msg.MessageID != message.BitfieldID {
		return nil, fmt.Errorf("invalid message type %d, peer must provide bitfield to provide client with available pieces", msg.MessageID)
	}

	return msg.Payload, nil
}

func New(peer tracker.Peer, infoHash, peerID string) (*Client, error) {
	address := peer.Address()
	log.Println("connecting to", address)

	conn, err := connection.TCP(address, 3)
	if err != nil {
		return nil, fmt.Errorf("connection to %s rejected", address)
	}

	h := handshake.New(infoHash, peerID)
	err = handshake.Request(conn, h)
	if err != nil {
		return nil, fmt.Errorf("connection to %s dropped due to reason %s", address, err)
	}

	log.Println("connected to", address)

	log.Println("requesting for bitfield")

	bitfield, err := receiveBitfield(conn)
	if err != nil {
		return nil, err
	}

	log.Println("bitfield received")

	return &Client{
		conn,
		peer,
		true,
		bitfield,
		infoHash,
		peerID,
	}, nil
}

func (c *Client) SendUnchoke() error {
	unchoke := message.New(message.UnchokeID)
	err := c.Conn.Send(unchoke.Serialize())
	return err
}

func (c *Client) SendInterested() error {
	interested := message.New(message.InterestedID)
	err := c.Conn.Send(interested.Serialize())
	return err
}

func (c *Client) SendRequest(index, begin, length int) error {
	payload := make([]byte, 0, 12)
	payload = append(payload, utility.ToBigEndian(index, 4)...)
	payload = append(payload, utility.ToBigEndian(begin, 4)...)
	payload = append(payload, utility.ToBigEndian(length, 4)...)
	log.Printf("request to download file %v\n", payload)
	request := message.New(message.RequestID, payload...).Serialize()
	log.Printf("request message is %v\n", request)
	err := c.Conn.Send(request)
	return err
}

func (c *Client) SendHave(index int) error {
	have := message.New(message.HaveID, utility.ToBigEndian(index, 4)...)
	t := have.Serialize()
	fmt.Printf("serialized have is %v\n", t)
	err := c.Conn.Send(have.Serialize())
	return err
}
