package logger

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestInit_textDebug(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })

	h := slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	slog.SetDefault(slog.New(&contextHandler{inner: h}))

	l := Init("debug", "text")
	require.NotNil(t, l)
}

func TestInit_json(t *testing.T) {
	l := Init("info", "json")
	require.NotNil(t, l)
}

func TestInit_levels(t *testing.T) {
	require.NotNil(t, Init("warn", "text"))
	require.NotNil(t, Init("error", "text"))
	require.NotNil(t, Init("unknown", "text"))
}

func TestContextHandler_WithAttrsWithGroup(t *testing.T) {
	var buf bytes.Buffer
	inner := slog.NewJSONHandler(&buf, nil)
	h := &contextHandler{inner: inner}
	h2 := h.WithAttrs([]slog.Attr{slog.String("k", "v")})
	require.NotNil(t, h2)
	h3 := h.WithGroup("g")
	require.NotNil(t, h3)
}

func TestContextHandler_Enabled(t *testing.T) {
	var buf bytes.Buffer
	inner := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})
	h := &contextHandler{inner: inner}
	require.False(t, h.Enabled(context.Background(), slog.LevelInfo))
	require.True(t, h.Enabled(context.Background(), slog.LevelWarn))
}

func TestContextHandler_Handle_addsContextFields(t *testing.T) {
	var buf bytes.Buffer
	inner := slog.NewJSONHandler(&buf, nil)
	h := &contextHandler{inner: inner}
	ctx := WithRequestID(context.Background(), "rid-1")
	ctx = WithUserID(ctx, "uid-1")
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "hello", 0)
	require.NoError(t, h.Handle(ctx, r))
	out := buf.String()
	require.True(t, strings.Contains(out, "rid-1"))
	require.True(t, strings.Contains(out, "uid-1"))
}

func TestContextFromters(t *testing.T) {
	ctx := context.Background()
	require.Equal(t, "", RequestIDFromContext(ctx))
	require.Equal(t, "", UserIDFromContext(ctx))
	ctx = WithRequestID(ctx, "r")
	ctx = WithUserID(ctx, "u")
	require.Equal(t, "r", RequestIDFromContext(ctx))
	require.Equal(t, "u", UserIDFromContext(ctx))
}
