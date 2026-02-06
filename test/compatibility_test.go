package test

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"
	"unsafe"

	"github.com/billyplus/fastproto"
	pb "github.com/billyplus/fastproto/test/compatibility"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Random data generators
func randString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.IntN(len(letters))]
	}
	return *(*string)(unsafe.Pointer(&b))
}

func randBytes(n int) []byte {
	b := make([]byte, n)
	rand.NewChaCha8([32]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32}).Read(b)
	return b
}

func randBool() bool {
	return rand.IntN(2) == 1
}

// Generate a random populated CompatibilityMsg
func generateRandomMsg() *pb.CompatibilityMsg {
	m := &pb.CompatibilityMsg{}

	// Scalar types
	m.DoubleField = rand.Float64()
	m.FloatField = rand.Float32()
	m.Int32Field = rand.Int32()
	m.Int64Field = rand.Int64()
	m.Uint32Field = rand.Uint32()
	m.Uint64Field = rand.Uint64()
	m.Sint32Field = rand.Int32()
	m.Sint64Field = rand.Int64()
	m.Fixed32Field = rand.Uint32()
	m.Fixed64Field = rand.Uint64()
	m.Sfixed32Field = rand.Int32()
	m.Sfixed64Field = rand.Int64()
	m.BoolField = randBool()
	m.StringField = randString(20)
	m.BytesField = randBytes(20)

	// Repeated types
	m.DoubleList = []float64{rand.Float64(), 0, math.MaxFloat64}
	m.FloatList = []float32{rand.Float32(), 0, math.MaxFloat32}
	m.Int32List = []int32{rand.Int32(), 0, math.MaxInt32, math.MinInt32}
	m.Int64List = []int64{rand.Int64(), 0, math.MaxInt64, math.MinInt64}
	m.Uint32List = []uint32{rand.Uint32(), 0, math.MaxUint32}
	m.Uint64List = []uint64{rand.Uint64(), 0, math.MaxUint64}
	m.Sint32List = []int32{rand.Int32(), 0, math.MaxInt32, math.MinInt32}
	m.Sint64List = []int64{rand.Int64(), 0, math.MaxInt64, math.MinInt64}
	m.Fixed32List = []uint32{rand.Uint32(), 0, math.MaxUint32}
	m.Fixed64List = []uint64{rand.Uint64(), 0, math.MaxUint64}
	m.Sfixed32List = []int32{rand.Int32(), 0, math.MaxInt32, math.MinInt32}
	m.Sfixed64List = []int64{rand.Int64(), 0, math.MaxInt64, math.MinInt64}
	m.BoolList = []bool{true, false, true}
	m.StringList = []string{randString(10), "", randString(50)}
	m.BytesList = [][]byte{randBytes(10), nil, randBytes(50)}

	// Maps
	m.MapStringString = map[string]string{randString(5): randString(10), "": "empty", "key": ""}
	m.MapStringInt32 = map[string]int32{randString(5): rand.Int32(), "max": math.MaxInt32}
	m.MapInt32String = map[int32]string{rand.Int32(): randString(10), 0: "zero"}
	m.MapInt64Msg = map[int64]*pb.ImportedMessage{
		1: {CreatedAt: timestamppb.Now(), Duration: durationpb.New(time.Hour)},
		2: nil, // nil message in map
	}
	m.MapUint32Enum = map[uint32]pb.Status{
		1: pb.Status_STATUS_START,
		2: pb.Status_STATUS_UNKNOWN,
	}

	// Enums
	m.StatusField = pb.Status_STATUS_RUNNING
	m.StatusList = []pb.Status{pb.Status_STATUS_START, pb.Status_STATUS_FINISHED}

	// Nested
	m.NestedField = &pb.Nested{Name: "nested", Id: 100}
	m.NestedList = []*pb.Nested{{Name: "n1", Id: 1}, {Name: "n2", Id: 2}}

	// Oneof (randomly pick one)
	switch rand.IntN(3) {
	case 0:
		m.Result = &pb.CompatibilityMsg_ErrorMsg{ErrorMsg: "error occurred"}
	case 1:
		m.Result = &pb.CompatibilityMsg_ErrorCode{ErrorCode: 500}
	case 2:
		m.Result = &pb.CompatibilityMsg_SuccessResponse{SuccessResponse: &pb.Nested{Name: "success", Id: 200}}
	}

	// Any
	anyMsg, _ := anypb.New(&pb.Nested{Name: "any_val", Id: 300})
	m.AnyField = anyMsg

	return m
}

func TestCompatibility(t *testing.T) {
	// rand.Seed(time.Now().UnixNano())

	tests := []struct {
		name      string
		msg       *pb.CompatibilityMsg
		checkZero bool
	}{
		{
			name: "Full Random Populated",
			msg:  generateRandomMsg(),
		},
		{
			name:      "Empty Message",
			msg:       &pb.CompatibilityMsg{},
			checkZero: true,
		},
		{
			name: "Nil Lists and Maps",
			msg: &pb.CompatibilityMsg{
				DoubleList: nil, MapStringString: nil,
			},
		},
		{
			name: "Empty Lists and Maps",
			msg: &pb.CompatibilityMsg{
				DoubleList: []float64{}, MapStringString: map[string]string{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			msg := tt.msg

			// Act 1: Marshal Compatibility
			// Marshal with fastproto
			dataFast, err := fastproto.Marshal(msg)
			assert.NoError(t, err, "fastproto.Marshal should not error")

			// Marshal with standard proto
			dataStd, err := proto.Marshal(msg)
			assert.NoError(t, err, "proto.Marshal should not error")

			// Assert 1: Compare Sizes
			if !tt.checkZero {
				// proto.Size might differ slightly if map ordering affects varint size? (usually not for size, but let's see)
				// Actually fastproto uses exact same logic usually.
				assert.Equal(t, proto.Size(msg), fastproto.Size(msg), "Size should match")
			}

			// Assert 2: Cross-Compatibility (Fast Encode -> Standard Decode)
			msgFromFast := &pb.CompatibilityMsg{}
			err = proto.Unmarshal(dataFast, msgFromFast)
			assert.NoError(t, err, "fastproto encoded data should be readable by proto.Unmarshal")
			assert.True(t, proto.Equal(msg, msgFromFast), "Fast encoded data should decode to equal object")

			// Assert 3: Cross-Compatibility (Standard Encode -> Fast Decode)
			msgFromStd := &pb.CompatibilityMsg{}
			err = fastproto.Unmarshal(dataStd, msgFromStd)
			assert.NoError(t, err, "proto encoded data should be readable by fastproto.Unmarshal")
			assert.True(t, proto.Equal(msg, msgFromStd), "Std encoded data should decode to equal object with Fast Unmarshal")

			// Assert 4: Round Trip
			// Already covered by Assert 2 and 3 implicitly, but checking explicit round trip
			msgRoundTrip := &pb.CompatibilityMsg{}
			dataRound, _ := fastproto.Marshal(msg)
			fastproto.Unmarshal(dataRound, msgRoundTrip)
			assert.True(t, proto.Equal(msg, msgRoundTrip), "Round trip should result in equal object")
		})
	}
}

func TestNilMessage(t *testing.T) {
	var msg *pb.CompatibilityMsg = nil

	t.Run("Marshal Nil", func(t *testing.T) {
		data, err := fastproto.Marshal(msg)
		assert.NoError(t, err)
		assert.Nil(t, data)
	})

	t.Run("Size Nil", func(t *testing.T) {
		assert.Equal(t, 0, fastproto.Size(msg))
	})
}

func TestInterfaceCompliance(t *testing.T) {
	msg := &pb.CompatibilityMsg{}
	_, okMarsh := interface{}(msg).(fastproto.Marshaler)
	_, okUnmarsh := interface{}(msg).(fastproto.Unmarshaler)
	_, okSizer := interface{}(msg).(fastproto.Sizer)

	assert.True(t, okMarsh, "Generated message should implement fastproto.Marshaler")
	assert.True(t, okUnmarsh, "Generated message should implement fastproto.Unmarshaler")
	assert.True(t, okSizer, "Generated message should implement fastproto.Sizer")
}
