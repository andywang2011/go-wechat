package common

import (
	"encoding/json"
	"fmt"
)

// APIError is a WeChat business failure: the HTTP call succeeded but the JSON
// envelope carries a non-zero errcode. Use errors.As to read the code.
type APIError struct {
	// Errcode is the non-zero WeChat error code.
	Errcode int
	// Errmsg is the message returned by WeChat.
	Errmsg string
}

// Error implements error.
func (e *APIError) Error() string {
	return fmt.Sprintf("wechat: errcode %d: %s", e.Errcode, e.Errmsg)
}

// DecodeResponse unmarshals a JSON body into result, but only when the
// envelope's errcode is zero. A non-zero errcode returns *APIError and leaves
// result untouched, so error responses never hand credentials or identifiers
// to the caller.
func DecodeResponse(body []byte, result interface{}) error {
	var env RespErr
	if err := json.Unmarshal(body, &env); err != nil {
		return err
	}
	if env.Errcode != 0 {
		return &APIError{Errcode: env.Errcode, Errmsg: env.Errmsg}
	}
	return json.Unmarshal(body, result)
}
