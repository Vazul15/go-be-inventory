package logger

import (
	"context"
	"log/slog"
	"runtime"
	"slices"
	"strconv"
	"time"

	"github.com/Vazul15/go-lib-logger/logctx"

	"github.com/google/uuid"
)

type Handler struct {
	backend    slog.Handler
	cfg        Config
	extractors []ContextExtractor
	scopes     [][]slog.Attr
	groups     []string
}

var _ slog.Handler = (*Handler)(nil)

func replaceBuiltin(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) != 0 {
		return attr
	}
	switch attr.Key {
	case slog.TimeKey:
		return slog.String(logctx.FieldDateTime, attr.Value.Time().UTC().Format(logctx.DateTimeFormat))
	case slog.LevelKey:
		return slog.String(logctx.FieldSeverity, attr.Value.String())
	case slog.MessageKey:
		attr.Key = logctx.FieldMessage
	}
	return attr
}

func (handler *Handler) Enabled(ctx context.Context, level slog.Level) bool {
	return handler.backend.Enabled(ctx, level)
}

func (handler *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := *handler
	next.scopes = slices.Clone(handler.scopes)
	for len(next.scopes) <= len(next.groups) {
		next.scopes = append(next.scopes, nil)
	}
	depth := len(next.groups)
	next.scopes[depth] = append(slices.Clone(next.scopes[depth]), attrs...)
	return &next
}

func (handler *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return handler
	}
	next := *handler
	next.groups = append(slices.Clone(handler.groups), name)
	return &next
}

func (handler *Handler) Handle(ctx context.Context, record slog.Record) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if !handler.Enabled(ctx, record.Level) {
		return nil
	}
	stamp := record.Time
	if stamp.IsZero() {
		stamp = time.Now()
	}
	correlation, _ := logctx.GetCorrelationID(ctx)
	output := slog.NewRecord(stamp, record.Level, record.Message, record.PC)
	output.AddAttrs(
		slog.String(logctx.FieldSourceIP, handler.cfg.SourceIP),
		slog.String(logctx.FieldApplicationID, handler.cfg.AppID),
		slog.String(logctx.FieldServiceID, handler.cfg.ServiceID()),
		slog.String(logctx.FieldServiceName, handler.cfg.AppName),
		slog.String(logctx.FieldServiceVer, handler.cfg.AppVersionTag),
		slog.String(logctx.FieldStatus, "INPROGRESS"),
		slog.String(logctx.FieldConfidential, "4"),
		slog.String(logctx.FieldID, uuid.NewString()),
		slog.String(logctx.FieldCorrelationID, correlation),
	)
	if request, ok := logctx.GetRequestID(ctx); ok {
		output.AddAttrs(slog.String(logctx.FieldRequestID, request))
	}
	if record.PC != 0 {
		frame, _ := runtime.CallersFrames([]uintptr{record.PC}).Next()
		output.AddAttrs(slog.String(logctx.FieldSource, frame.Function+"$$"+strconv.Itoa(frame.Line)))
	}
	cleaner := newAttrCleaner()
	for _, extract := range handler.extractors {
		for _, attr := range extract(ctx) {
			output.AddAttrs(cleaner.clean(attr, true))
		}
	}
	output.AddAttrs(handler.collectLayers(record, cleaner)...)
	for _, key := range []string{logctx.FieldData, logctx.FieldErrorCode, logctx.FieldErrorMessage} {
		if attr, ok := cleaner.special[key]; ok {
			output.AddAttrs(attr)
		}
	}
	output.AddAttrs(slog.String(logctx.FieldTopic, cleaner.topic))
	return handler.backend.Handle(ctx, output)
}

func (handler *Handler) collectLayers(record slog.Record, cleaner *attrCleaner) []slog.Attr {
	depth := len(handler.groups)
	layers := make([][]slog.Attr, depth+1)
	for index, attrs := range handler.scopes {
		for _, attr := range attrs {
			layers[index] = append(layers[index], cleaner.clean(attr, index == 0))
		}
	}
	record.Attrs(func(attr slog.Attr) bool {
		layers[depth] = append(layers[depth], cleaner.clean(attr, depth == 0))
		return true
	})
	for index := depth; index > 0; index-- {
		layers[index-1] = append(layers[index-1], slog.Attr{Key: handler.groups[index-1], Value: slog.GroupValue(layers[index]...)})
	}
	return layers[0]
}

type attrCleaner struct {
	topic   string
	special map[string]slog.Attr
}

func newAttrCleaner() *attrCleaner {
	return &attrCleaner{
		topic:   "APPLICATION",
		special: make(map[string]slog.Attr),
	}
}

func (cleaner *attrCleaner) clean(attr slog.Attr, root bool) slog.Attr {
	attr.Value = attr.Value.Resolve()
	if attr.Value.Kind() == slog.KindGroup {
		children := make([]slog.Attr, 0, len(attr.Value.Group()))
		for _, child := range attr.Value.Group() {
			children = append(children, cleaner.clean(child, root && attr.Key == ""))
		}
		attr.Value = slog.GroupValue(children...)
	}
	switch attr.Key {
	case logctx.FieldSecurity:
		if attr.Value.Kind() == slog.KindBool && attr.Value.Bool() {
			cleaner.topic = "APPLICATION SECURITY"
		}
		return slog.Attr{}
	case logctx.FieldData, logctx.FieldErrorCode, logctx.FieldErrorMessage:
		cleaner.special[attr.Key] = attr
		return slog.Attr{}
	case slog.TimeKey, slog.LevelKey, slog.MessageKey, logctx.FieldDateTime, logctx.FieldSeverity, logctx.FieldMessage,
		logctx.FieldSourceIP, logctx.FieldApplicationID, logctx.FieldServiceID, logctx.FieldServiceName, logctx.FieldServiceVer,
		logctx.FieldStatus, logctx.FieldConfidential, logctx.FieldID, logctx.FieldCorrelationID, logctx.FieldRequestID, logctx.FieldSource, logctx.FieldTopic:
		if root {
			return slog.Attr{}
		}
	}
	return attr
}
