package httpx

import (
	"encoding/json"
	"net/http"
)

type Code string


// A fixed list of error codes your API can return. 
const (
	CodeInvalidID Code = "invalid_id"
	CodeInvalidRequest Code = "invalid_request"
	CodeInternalServerError Code = "internal_server_error"
	CodeNotFound Code = "not_found"
	CodeUnauthorized Code = "unauthorized"
	CodeForbidden Code = "forbidden"
	CodeBadRequest Code = "bad_request"
	CodeUnprocessableEntity Code = "unprocessable_entity"
	CodeTooManyRequests Code = "too_many_requests"
	CodeServiceUnavailable Code = "service_unavailable"
	CodeGatewayTimeout Code = "gateway_timeout"
	CodeNotImplemented Code = "not_implemented"
	CodeBadGateway Code = "bad_gateway"
	CodeConflict Code = "conflict"
	CodeGone Code = "gone"
	CodeLengthRequired Code = "length_required"
	CodeMethodNotAllowed Code = "method_not_allowed"
	CodeMisdirectedRequest Code = "misdirected_request"
	CodeMovedPermanently Code = "moved_permanently"
	CodeMovedTemporarily Code = "moved_temporarily"
	CodeMultipleChoices Code = "multiple_choices"
	CodeMultiStatus Code = "multi_status"
	CodeNetworkAuthenticationRequired Code = "network_authentication_required"
	CodeNoContent Code = "no_content"
	CodeNonAuthoritativeInformation Code = "non_authoritative_information"
	CodeNotAcceptable Code = "not_acceptable"
	CodeNotModified Code = "not_modified"
)

type errorPayload struct{ // errorPayload = the inner part (code + message)
	Code Code `json:"code"`
	Message string `json:"message"`
	Field string `json:"field,omitempty"`
}

type errorEnvelope struct{ // errorEnvelope = the wrapper that puts it under an "error" key
	Error errorPayload `json:"error"`
}

// ^ they both define how our error looks like:
//{
//	"error": {
//	  "code": "not_found",
//	  "message": "listing not found"
//	}
//  }

// httpx.Error — generic errors
func Error(w http.ResponseWriter,status int, message string, code Code){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(errorEnvelope{Error: errorPayload{Code: code, Message: message}})
}

// httpx.ValidationError — field-specific errors
func ValidationError(w http.ResponseWriter,status int, message string, code Code, field string){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(errorEnvelope{Error: errorPayload{Code: code, Message: message, Field: field}})
}