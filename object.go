package moqtransport

import "time"

type ObjectForwardingPreference int

const (
	ObjectForwardingPreferenceSubgroup ObjectForwardingPreference = 0x00
	ObjectForwardingPreferenceDatagram
)

// An Object is a MoQ Object.
type Object struct {
	GroupID              uint64
	ObjectID             uint64
	ForwardingPreference ObjectForwardingPreference
	SubGroupID           uint64
	Payload              []byte
	RxTime               time.Time // when the object was received from the QUIC stream
}
