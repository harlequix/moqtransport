package moqtransport

import (
	"github.com/mengelbart/moqtransport/internal/wire"
	"github.com/mengelbart/qlog"
	"github.com/mengelbart/qlog/moqt"
)

type Subgroup struct {
	qlogger *qlog.Logger

	stream     SendStream
	groupID    uint64
	subgroupID uint64
}

func newSubgroup(stream SendStream, trackAlias, groupID, subgroupID uint64, publisherPriority uint8, qlogger *qlog.Logger) (*Subgroup, error) {
	shgm := &wire.SubgroupHeaderMessage{
		TrackAlias:        trackAlias,
		GroupID:           groupID,
		SubgroupID:        subgroupID,
		PublisherPriority: publisherPriority,
	}
	buf := make([]byte, 0, 40)
	buf = shgm.Append(buf)
	_, err := stream.Write(buf)
	if err != nil {
		return nil, err
	}
	if qlogger != nil {
		qlogger.Log(moqt.StreamTypeSetEvent{
			Owner:      moqt.GetOwner(moqt.OwnerLocal),
			StreamID:   stream.StreamID(),
			StreamType: moqt.StreamTypeSubgroupHeader,
		})
	}
	return &Subgroup{
		qlogger:    qlogger,
		stream:     stream,
		groupID:    groupID,
		subgroupID: subgroupID,
	}, nil
}

func (s *Subgroup) WriteObject(objectID uint64, payload []byte) (int, error) {
	var buf []byte
	if len(payload) > 0 {
		buf = make([]byte, 0, 16+len(payload))
	} else {
		buf = make([]byte, 0, 24)
	}
	o := wire.ObjectMessage{
		ObjectID:      objectID,
		ObjectPayload: payload,
	}
	buf = o.AppendSubgroup(buf)
	_, err := s.stream.Write(buf)
	if err != nil {
		return 0, err
	}
	if s.qlogger != nil {
		gid := new(uint64)
		sid := new(uint64)
		*gid = s.groupID
		*sid = s.subgroupID
		s.qlogger.Log(moqt.SubgroupObjectEvent{
			EventName:              moqt.SubgroupObjectEventCreated,
			StreamID:               s.stream.StreamID(),
			GroupID:                gid,
			SubgroupID:             sid,
			ObjectID:               objectID,
			ExtensionHeadersLength: 0,
			ExtensionHeaders:       nil,
			ObjectPayloadLength:    uint64(len(payload)),
			ObjectStatus:           0,
			ObjectPayload: qlog.RawInfo{
				Length:        uint64(len(payload)),
				PayloadLength: uint64(len(payload)),
				Data:          payload,
			},
		})
	}
	return len(payload), nil
}

// SetReliableBoundary marks all data written to this subgroup's stream so far
// as reliable. When the stream is later reset, the reliable prefix (containing
// complete objects) is still delivered to the receiver.
func (s *Subgroup) SetReliableBoundary() {
	s.stream.SetReliableBoundary()
}

// Reset resets the subgroup's stream, discarding any data after the last
// reliable boundary. Use after SetReliableBoundary to implement partial
// delivery (RESET_STREAM_AT).
func (s *Subgroup) Reset(code uint32) {
	s.stream.Reset(code)
}

// Close closes the subgroup.
func (s *Subgroup) Close() error {
	return s.stream.Close()
}
