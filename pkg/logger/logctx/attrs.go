package logctx

import "log/slog"

const (
	FieldDateTime      = "datetime"
	FieldSeverity      = "severity"
	FieldTopic         = "topic"
	FieldSourceIP      = "sourceIp"
	FieldApplicationID = "applicationId"
	FieldServiceID     = "serviceId"
	FieldServiceName   = "serviceName"
	FieldServiceVer    = "serviceVersion"
	FieldStatus        = "status"
	FieldID            = "id"
	FieldThread        = "thread"
	FieldCorrelationID = "correlationId"
	FieldRequestID     = "requestId"
	FieldSource        = "source"
	FieldConfidential  = "confidentiality"
	FieldMessage       = "message"
	FieldData          = "metaData"
	FieldErrorCode     = "errorCode"
	FieldErrorMessage  = "errorMessage"
	FieldSecurity      = "security"
	DateTimeFormat     = "2006-01-02 15:04:05.000Z"
)

func Security() slog.Attr                   { return slog.Bool(FieldSecurity, true) }
func Data(value any) slog.Attr              { return slog.Any(FieldData, value) }
func ErrorCode(code string) slog.Attr       { return slog.String(FieldErrorCode, code) }
func ErrorMessage(message string) slog.Attr { return slog.String(FieldErrorMessage, message) }
