package resterror

// ErrorMessage is a single error entry in an ErrorResponse envelope.
type ErrorMessage struct {
	Code   string            `json:"code"`
	Params map[string]string `json:"params"`
}

// ErrorResponse is the JSON envelope written by restserver.RespondError:
//
//	{"errors": [{"code": "...", "params": {"message": "..."}}], "data": null}
type ErrorResponse struct {
	Errors []ErrorMessage `json:"errors"`
	Data   any            `json:"data"`
}
