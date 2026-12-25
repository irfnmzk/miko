package cloud

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	frameTypeInput       = "input_stream_data"
	frameTypeOutput      = "output_stream_data"
	frameTypeAcknowledge = "acknowledge"
	frameTypeClosed      = "channel_closed"

	payloadOutput            = 1
	payloadHandshakeRequest  = 5
	payloadHandshakeResponse = 6
	payloadHandshakeComplete = 7
	payloadFlag              = 10

	flagTerminate = 2

	frameFlagsData        = 0
	frameFlagsFirst       = 1
	frameFlagsAcknowledge = 3

	frameSchemaVersion  = 1
	frameHeaderLength   = 116
	frameTypeOffset     = 4
	frameTypeLength     = 32
	frameSchemaOffset   = 36
	frameCreatedOffset  = 40
	frameSequenceOffset = 48
	frameFlagsOffset    = 56
	frameIDOffset       = 64
	frameDigestOffset   = 80
	framePayloadType    = 112
	framePayloadLength  = 116
	framePayloadOffset  = 120
)

var errShortFrame = errors.New("the tunnel sent an incomplete message")

type frameID [16]byte

type frame struct {
	kind        string
	sequence    int64
	flags       uint64
	id          frameID
	payloadType uint32
	payload     []byte
}

func newFrameID() frameID {
	var id frameID
	rand.Read(id[:])
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	return id
}

func (id frameID) String() string {
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[0:4], id[4:6], id[6:8], id[8:10], id[10:])
}

func (message frame) encode(now time.Time) []byte {
	encoded := make([]byte, framePayloadOffset+len(message.payload))
	binary.BigEndian.PutUint32(encoded, frameHeaderLength)
	copy(encoded[frameTypeOffset:], message.kind+strings.Repeat(" ", frameTypeLength-len(message.kind)))
	binary.BigEndian.PutUint32(encoded[frameSchemaOffset:], frameSchemaVersion)
	binary.BigEndian.PutUint64(encoded[frameCreatedOffset:], uint64(now.UnixMilli()))
	binary.BigEndian.PutUint64(encoded[frameSequenceOffset:], uint64(message.sequence))
	binary.BigEndian.PutUint64(encoded[frameFlagsOffset:], message.flags)
	copy(encoded[frameIDOffset:], message.id[8:])
	copy(encoded[frameIDOffset+8:], message.id[:8])
	digest := sha256.Sum256(message.payload)
	copy(encoded[frameDigestOffset:], digest[:])
	binary.BigEndian.PutUint32(encoded[framePayloadType:], message.payloadType)
	binary.BigEndian.PutUint32(encoded[framePayloadLength:], uint32(len(message.payload)))
	copy(encoded[framePayloadOffset:], message.payload)
	return encoded
}

func decodeFrame(encoded []byte) (frame, error) {
	if len(encoded) < framePayloadOffset {
		return frame{}, errShortFrame
	}
	headerLength := uint64(binary.BigEndian.Uint32(encoded))
	if headerLength < framePayloadType || headerLength+4 > uint64(len(encoded)) {
		return frame{}, errShortFrame
	}
	payloadStart := headerLength + 4
	payloadEnd := payloadStart + uint64(binary.BigEndian.Uint32(encoded[headerLength:]))
	if payloadEnd > uint64(len(encoded)) {
		return frame{}, errShortFrame
	}
	message := frame{
		kind:        strings.TrimRight(string(encoded[frameTypeOffset:frameTypeOffset+frameTypeLength]), " \x00"),
		sequence:    int64(binary.BigEndian.Uint64(encoded[frameSequenceOffset:])),
		flags:       binary.BigEndian.Uint64(encoded[frameFlagsOffset:]),
		payloadType: binary.BigEndian.Uint32(encoded[framePayloadType:]),
		payload:     encoded[payloadStart:payloadEnd],
	}
	copy(message.id[8:], encoded[frameIDOffset:frameIDOffset+8])
	copy(message.id[:8], encoded[frameIDOffset+8:frameIDOffset+16])
	return message, nil
}
