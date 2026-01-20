package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	case1(logger)
	case2(logger)
	case3(logger)
	case4()
}

func case1(logger *slog.Logger) {
	g := slog.Group("user",
		slog.String("id", "00001"),
		slog.String("name", "Bob"),
	)
	// {"level":"INFO","msg":"Group","user":{"id":"00001","name":"Bobs"}}
	logger.Info("Group", g)
}

func case2(logger *slog.Logger) {
	g := slog.Group("user",
		slog.String("id", "00001"),
		slog.String("name", "Bob"),
	)
	// {"level":"INFO","msg":"Group","user":{"id":"00001","name":"Bobs"}}
	logger.Info("Group", g)
}

func case3(logger *slog.Logger) {
	attrs := []slog.Attr{
		slog.String("id", "00001"),
		slog.String("name", "Bob"),
	}

	showAge := true
	if showAge {
		attrs = append(attrs, slog.Int("age", 36))
	}

	// []slog.Attr doesn't match []any となり動かない
	// g := slog.Group("user", attrs...)

	g := slog.Any("user", slog.GroupValue(attrs...))

	logger.Info("Group", g)
}

func case4() {
	logger := slog.New(NewSourceHandler(slog.NewJSONHandler(os.Stdout, nil)))
	g := slog.Group("user",
		slog.String("id", "00001"),
		slog.String("name", "Bob"),
	)
	logger.Info("Group", g)
}

type SourceHandler struct {
	h slog.Handler
}

func NewSourceHandler(h slog.Handler) *SourceHandler {
	return &SourceHandler{
		h: h,
	}
}

func (sh SourceHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return sh.h.Enabled(ctx, level)
}

func (sh SourceHandler) Handle(ctx context.Context, r slog.Record) error {
	// ソース情報を出力
	if src := r.Source(); src != nil {
		fmt.Printf("LOG from %s:%d (%s)\n", src.File, src.Line, src.Function)
	}
	return sh.h.Handle(ctx, r)
}

func (sh SourceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return SourceHandler{h: sh.h.WithAttrs(attrs)}
}

func (sh SourceHandler) WithGroup(name string) slog.Handler {
	return SourceHandler{h: sh.h.WithGroup(name)}
}
