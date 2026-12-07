package stratum

import (
	"errors"
	"math"
)

// MiningSubscribeParams is sent from the client to the pool.
// It is used to subscribe to work from a pool, and is required before submitting shares.
type MiningSubscribeParams struct {
	UserAgent   string // required
	Extranonce1 *ID    // optional extranonce subscription
}

// FromRequest parses the [MiningSubscribeParams] from a [Request].
// NOTE: The provided extranonce1 will be truncated to 4 bytes if longer.
func (p *MiningSubscribeParams) FromRequest(r *Request) error {
	if r.Method != MethodMiningSubscribe.String() {
		return errors.New("incorrect method")
	}
	l := len(r.Params)
	/// NOTE: braiins OS sends 4 params: UA, optional id (may be nil), stratum host:port, and something else (nil in the traffic i got)
	/// TODO: figure out what the last param is, and expose both?
	/// TODO: what other param combos are there?
	if l == 0 {
		return nil
	}

	var ok bool
	p.UserAgent, ok = r.Params[0].(string)
	if !ok {
		return errors.New("invalid user agent (not string)")
	}

	if l == 1 {
		p.Extranonce1 = nil
		return nil
	}

	/// FIXME: whatsminer/1.1 requests an 8-byte en1?? why bruh
	/// may be nil
	idstr, ok := r.Params[1].(string)
	if ok {
		if len(idstr) < 8 {
			return errors.New("invalid session id (expected 4 bytes)")
		}

		/// extranonce1 may get truncated??
		/// from cks bitcointalk thread:
		//
		// [2013-02-25 10:33:00] SEND: {"id": 2, "method": "mining.subscribe", "params": ["cgminer/2.10.5", "02000000b507a8fd1ea2b7d9cdec867086f6935228aba1540154f83930377ea5a2e37108"]}
		// [2013-02-25 10:33:00] RECVD: {"result": [[["mining.notify", "02000000c33cfaa37a964c2ba76c78b99dc170a1b1fe7a5fe025f72e89afba7fc6f23d0e"], ["mining.set_difficulty", "02000000c33cfaa37a964c2ba76c78b99dc170a1b1fe7a5fe025f72e89afba7fc6f23d0e2"]], "02000000", 4], "id": 2, "error": null}
		// [2013-02-25 10:33:00] Pool 0 stratum session id: 02000000c33cfaa37a964c2ba76c78b99dc170a1b1fe7a5fe025f72e89afba7fc6f23d0e
		// [2013-02-25 10:33:00] Pool 0 confirmed mining.subscribe with extranonce1 02000000 extran2size 4
		/// cgminer logs pool en1 directly, meaning pool truncates!
		id, err := DecodeID(idstr[:8])
		if err != nil {
			return err
		}

		p.Extranonce1 = &id
	}

	return nil
}

// ToRequest creates a [Request] from the [MiningSubscribeParams].
func (p *MiningSubscribeParams) ToRequest(id MessageID) *Request {
	if p.Extranonce1 == nil {
		return NewRequest(id, MethodMiningSubscribe, []any{p.UserAgent})
	}
	return NewRequest(id, MethodMiningSubscribe, []any{p.UserAgent, p.Extranonce1.String()})
}

// A MiningSubscription is a 2-element json array containing a method and a session id.
type MiningSubscription struct {
	Method    Method
	SessionID ID
}

type MiningSubscribeResult struct {
	Subscriptions   []MiningSubscription
	Extranonce1     ID
	Extranonce2Size uint32
}

// FromResponse parses the [MiningSubscribeResult] from a [Response].
func (p *MiningSubscribeResult) FromResponse(r *Response) error {
	result, ok := r.Result.([]any)
	if !ok {
		return errors.New("invalid result type; should be array")
	}

	if len(result) != 3 {
		return errors.New("invalid parameter length; must be 3")
	}

	subscriptions, ok := result[0].([]any)
	if !ok {
		return errors.New("invalid subscriptions type; should be array")
	}

	idstr, ok := result[1].(string)
	if !ok {
		return errors.New("invalid session id")
	}

	rawExtranonce2Size, ok := result[2].(float64)
	if !ok {
		return errors.New("invalid extranonce2 size; should be a number")
	}
	if math.IsNaN(rawExtranonce2Size) || math.IsInf(rawExtranonce2Size, 0) ||
		rawExtranonce2Size < 0 || rawExtranonce2Size > math.MaxUint32 ||
		rawExtranonce2Size != math.Trunc(rawExtranonce2Size) {
		return errors.New("extranonce2 size must be an integer between 0 and 2^32-1")
	}

	p.Extranonce2Size = uint32(rawExtranonce2Size)

	var err error
	p.Subscriptions = make([]MiningSubscription, len(subscriptions))
	for i, rawSubscription := range subscriptions {
		subscription, ok := rawSubscription.([]any)
		if !ok {
			return errors.New("invalid subscription type; should be array")
		}
		if len(subscription) != 2 {
			return errors.New("incorrect subscription length; must be 2")
		}

		method, ok := subscription[0].(string)
		if !ok {
			return errors.New("invalid subscription method; should be string")
		}
		sessionID, ok := subscription[1].(string)
		if !ok {
			return errors.New("invalid subscription session id; should be string")
		}

		p.Subscriptions[i].Method = DecodeMethod(method)
		p.Subscriptions[i].SessionID, err = DecodeID(sessionID)
		if err != nil {
			return err
		}
	}

	p.Extranonce1, err = DecodeID(idstr)
	if err != nil {
		return err
	}

	return nil
}

// ToResponse creates a [Response] from the [MiningSubscribeResult].
func (p *MiningSubscribeResult) ToResponse(m MessageID) *Response {
	subscriptions := make([][]string, len(p.Subscriptions))
	for i := 0; i < len(p.Subscriptions); i++ {
		subscriptions[i] = make([]string, 2)

		method, err := EncodeMethod(p.Subscriptions[i].Method)
		if err != nil {
			/// TODO: return error? i dont wanna change just this function sig
			return NewResponse(0, nil)
		}

		subscriptions[i][0] = method
		subscriptions[i][1] = p.Subscriptions[i].SessionID.String()
	}

	result := make([]any, 3)
	result[0] = subscriptions
	result[1] = p.Extranonce1.String()
	result[2] = p.Extranonce2Size

	return NewResponse(m, result)
}
