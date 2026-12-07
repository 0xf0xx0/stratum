package stratum

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"math"
	"strings"
	"testing"

	"github.com/btcsuite/btcd/chainhash/v2"
)

func TestUint32Encoding(t *testing.T) {
	values := []uint32{0, 1, 0x01020304, 0x1fffe000, math.MaxUint32}
	for _, value := range values {
		var bigEndian [4]byte
		binary.BigEndian.PutUint32(bigEndian[:], value)
		wantBigEndian := hex.EncodeToString(bigEndian[:])
		if got := encodeBigEndian(value); got != wantBigEndian {
			t.Errorf("encodeBigEndian(%#x) = %q, want %q", value, got, wantBigEndian)
		}
		if got, err := decodeBigEndian(wantBigEndian); err != nil || got != value {
			t.Errorf("decodeBigEndian(%q) = %#x, %v, want %#x", wantBigEndian, got, err, value)
		}

		var littleEndian [4]byte
		binary.LittleEndian.PutUint32(littleEndian[:], value)
		wantLittleEndian := hex.EncodeToString(littleEndian[:])
		if got := encodeLittleEndian(value); got != wantLittleEndian {
			t.Errorf("encodeLittleEndian(%#x) = %q, want %q", value, got, wantLittleEndian)
		}
		if got, err := decodeLittleEndian(wantLittleEndian); err != nil || got != value {
			t.Errorf("decodeLittleEndian(%q) = %#x, %v, want %#x", wantLittleEndian, got, err, value)
		}
	}

	for _, invalid := range []string{"", "00", "0000000", "000000000", "gggggggg"} {
		if _, err := decodeBigEndian(invalid); err == nil {
			t.Errorf("decodeBigEndian(%q) unexpectedly succeeded", invalid)
		}
		if _, err := decodeLittleEndian(invalid); err == nil {
			t.Errorf("decodeLittleEndian(%q) unexpectedly succeeded", invalid)
		}
	}
}

func TestSwapWordEndiannessHandlesPartialWords(t *testing.T) {
	tests := []struct {
		input []byte
		want  []byte
	}{
		{input: nil, want: []byte{}},
		{input: []byte{1}, want: []byte{1}},
		{input: []byte{1, 2, 3}, want: []byte{1, 2, 3}},
		{input: []byte{1, 2, 3, 4}, want: []byte{4, 3, 2, 1}},
		{input: []byte{1, 2, 3, 4, 5}, want: []byte{4, 3, 2, 1, 5}},
		{input: []byte{1, 2, 3, 4, 5, 6, 7, 8, 9}, want: []byte{4, 3, 2, 1, 8, 7, 6, 5, 9}},
	}
	for _, test := range tests {
		got := swapWordEndianness(test.input)
		if string(got) != string(test.want) {
			t.Errorf("swapWordEndianness(%v) = %v, want %v", test.input, got, test.want)
		}
	}
}

func TestMiningConfigureRejectsInvalidParameterTypes(t *testing.T) {
	tests := []struct {
		name   string
		params []any
	}{
		{name: "non-string extension", params: []any{[]any{"version-rolling", 1.0}, map[string]any{}}},
		{name: "non-map parameters", params: []any{[]any{"version-rolling"}, "invalid"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := &Request{Method: MethodMiningConfigure.String(), Params: test.params}
			var params MiningConfigureParams
			if err := params.FromRequest(request); err == nil {
				t.Fatal("FromRequest unexpectedly succeeded")
			}
		})
	}
}

func TestMiningConfigureVersionRollingTypes(t *testing.T) {
	tests := []struct {
		name        string
		minBitCount any
	}{
		{name: "mask", minBitCount: nil},
		{name: "negative", minBitCount: -1.0},
		{name: "too large", minBitCount: 256.0},
		{name: "fractional", minBitCount: 1.5},
		{name: "infinite", minBitCount: math.Inf(1)},
		{name: "not a number", minBitCount: math.NaN()},
		{name: "wrong type", minBitCount: "16"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			params := MiningConfigureParams{Parameters: map[string]any{}}
			if test.name == "mask" {
				params.Parameters["version-rolling.mask"] = 1.0
			} else {
				params.Parameters["version-rolling.mask"] = "1fffe000"
				params.Parameters["version-rolling.min-bit-count"] = test.minBitCount
			}
			if _, err := params.GetVersionRolling(); err == nil {
				t.Fatal("GetVersionRolling unexpectedly succeeded")
			}
		})
	}

	params := MiningConfigureParams{Parameters: map[string]any{
		"version-rolling.mask":          "1fffe000",
		"version-rolling.min-bit-count": uint8(16),
	}}
	configuration, err := params.GetVersionRolling()
	if err != nil {
		t.Fatalf("GetVersionRolling returned an error for a locally built request: %v", err)
	}
	if configuration.MinBitCount != 16 {
		t.Fatalf("MinBitCount = %d, want 16", configuration.MinBitCount)
	}
}

func TestMiningConfigureSettersInitializeZeroValues(t *testing.T) {
	var params MiningConfigureParams
	if err := params.SetVersionRolling(VersionRollingConfigurationRequest{Mask: 0x1fffe000, MinBitCount: 16}); err != nil {
		t.Fatal(err)
	}
	if err := params.SetMinimumDifficulty(1); err != nil {
		t.Fatal(err)
	}
	if err := params.SetInfo(InfoConfigurationRequest{ConnectionURL: "stratum.example"}); err != nil {
		t.Fatal(err)
	}

	var result MiningConfigureResult
	if err := result.SetVersionRolling(VersionRollingConfigurationResult{Accepted: true, Mask: 0x1fffe000}); err != nil {
		t.Fatal(err)
	}
	if err := result.SetMinimumDifficulty(true); err != nil {
		t.Fatal(err)
	}
	if err := result.SetSubscribeExtranonce(true); err != nil {
		t.Fatal(err)
	}
	if err := result.SetInfo(true); err != nil {
		t.Fatal(err)
	}
}

func TestMiningConfigureResultFromResponse(t *testing.T) {
	response := &Response{Result: map[string]any{"version-rolling": true, "version-rolling.mask": "1fffe000"}}
	var result MiningConfigureResult
	if err := result.FromResponse(response); err != nil {
		t.Fatalf("FromResponse rejected a decoded JSON object: %v", err)
	}
	if configuration := result.GetVersionRolling(); configuration == nil || !configuration.Accepted || configuration.Mask != 0x1fffe000 {
		t.Fatalf("unexpected version rolling result: %+v", configuration)
	}
}

func TestMiningSubscribeResultRejectsInvalidTypes(t *testing.T) {
	validSubscription := func() []any {
		return []any{"mining.notify", "00000001"}
	}
	tests := []struct {
		name   string
		result []any
	}{
		{name: "subscriptions not array", result: []any{"invalid", "00000002", 4.0}},
		{name: "size not number", result: []any{[]any{}, "00000002", "4"}},
		{name: "negative size", result: []any{[]any{}, "00000002", -1.0}},
		{name: "fractional size", result: []any{[]any{}, "00000002", 4.5}},
		{name: "infinite size", result: []any{[]any{}, "00000002", math.Inf(1)}},
		{name: "nan size", result: []any{[]any{}, "00000002", math.NaN()}},
		{name: "oversized size", result: []any{[]any{}, "00000002", float64(math.MaxUint32) + 1}},
		{name: "subscription not array", result: []any{[]any{"invalid"}, "00000002", 4.0}},
		{name: "subscription wrong length", result: []any{[]any{[]any{"mining.notify"}}, "00000002", 4.0}},
		{name: "method not string", result: []any{[]any{[]any{1.0, "00000001"}}, "00000002", 4.0}},
		{name: "session id not string", result: []any{[]any{[]any{"mining.notify", 1.0}}, "00000002", 4.0}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var result MiningSubscribeResult
			if err := result.FromResponse(&Response{Result: test.result}); err == nil {
				t.Fatal("FromResponse unexpectedly succeeded")
			}
		})
	}

	var result MiningSubscribeResult
	validResult := []any{[]any{validSubscription()}, "00000002", 4.0}
	if err := result.FromResponse(&Response{Result: validResult}); err != nil {
		t.Fatalf("FromResponse rejected valid parameters: %v", err)
	}
}

func TestMiningSubmitRejectsInvalidVersionMaskLengths(t *testing.T) {
	for _, mask := range []string{"", "00", "000000", "0000000000", "gggggggg"} {
		request := &Request{
			Method: MethodMiningSubmit.String(),
			Params: []any{"worker", "job", "00", "00000000", "00000000", mask},
		}
		var params MiningSubmitParams
		if err := params.FromRequest(request); err == nil {
			t.Errorf("FromRequest accepted version mask %q", mask)
		}
	}
}

func TestMiningNotifyNilPreviousBlockHash(t *testing.T) {
	var params MiningNotifyParams
	notification := params.ToNotification()
	if got := notification.Params[1]; got != strings.Repeat("0", chainhash.HashSize*2) {
		t.Fatalf("nil previous block hash encoded as %v", got)
	}
	if _, err := notification.Marshal(); err != nil {
		t.Fatalf("Marshal returned an error: %v", err)
	}
}

func TestMiningNotifyHashEncoding(t *testing.T) {
	hash := chainhash.Hash{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	params := MiningNotifyParams{PrevBlockHash: &hash}
	notification := params.ToNotification()
	want := hex.EncodeToString(swapWordEndianness(hash[:]))
	if got := notification.Params[1]; got != want {
		t.Fatalf("previous block hash = %v, want %s", got, want)
	}
}

func TestMarshalMatchesSonic(t *testing.T) {
	tests := []struct {
		name    string
		message Message
	}{
		{name: "request", message: &Request{MessageID: 1, Method: MethodMiningSubscribe.String(), Params: []any{"<miner>"}}},
		{name: "notification", message: &Notification{Method: MethodClientShowMessage.String(), Params: []any{"<message>"}}},
		{name: "response", message: &Response{MessageID: 1, Result: true}},
		{name: "error response", message: NewErrorResponse(1, Error{Code: 20, Message: "<error>"})},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			want, err := s.Marshal(test.message)
			if err != nil {
				t.Fatal(err)
			}
			want = append(want, '\n')
			got, err := test.message.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("Marshal() = %q, want %q", got, want)
			}
		})
	}
}

var benchmarkString string
var benchmarkUint32 uint32
var benchmarkError error

func BenchmarkEncodeBigEndian(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		benchmarkString = encodeBigEndian(0x1fffe000)
	}
}

func BenchmarkEncodeLittleEndian(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		benchmarkString = encodeLittleEndian(0x1fffe000)
	}
}

func BenchmarkDecodeBigEndian(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		benchmarkUint32, benchmarkError = decodeBigEndian("1fffe000")
	}
}

func BenchmarkDecodeLittleEndian(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		benchmarkUint32, benchmarkError = decodeLittleEndian("00e0ff1f")
	}
}
