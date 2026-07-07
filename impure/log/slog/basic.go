package basic

import (
	"context"
	"log/slog"
	"strings"

	"github.com/tetratelabs/wazero"
	wa "github.com/tetratelabs/wazero/api"
)

func SetLevel(lvl slog.Level) { slog.SetLogLoggerLevel(lvl) }

func LogBasic(ctx context.Context, lvl slog.Level, msg string) {
	slog.Log(ctx, lvl, msg)
}

func LogBasicForWazero(
	ctx context.Context,
	lvl slog.Level,
	mem wa.Memory,
	msgPtr uint32,
	msgLen uint32,
	buf *strings.Builder,
) {
	bytes, ok := mem.Read(msgPtr, msgLen)
	if !ok {
		LogBasic(ctx, slog.LevelDebug, "INVALID MESSAGE RECEIVED")
	}

	var sbuf *strings.Builder

	if nil == buf {
		sbuf = &strings.Builder{}
	}

	sbuf.Reset()

	_, _ = sbuf.Write(bytes) // always ok unless OOM

	LogBasic(ctx, lvl, sbuf.String())
}

func LogBasicForWazeroRaw(
	ctx context.Context,
	lvl slog.Level,
	mdl wa.Module,
	stack []uint64,
) {
	var mem wa.Memory = mdl.Memory()

	var sptr uint64 = stack[0]
	var slen uint64 = stack[1]

	var msgPtr uint32 = wa.DecodeU32(sptr)
	var msgLen uint32 = wa.DecodeU32(slen)

	LogBasicForWazero(
		ctx,
		lvl,
		mem,
		msgPtr,
		msgLen,
		nil, // use new builder everytime for simplicity
	)
}

func BuilderForWazero(lvl slog.Level) wa.GoModuleFunc {
	return func(ctx context.Context, mdl wa.Module, stack []uint64) {
		LogBasicForWazeroRaw(
			ctx,
			lvl,
			mdl,
			stack,
		)
	}
}

var DebugBasicForWazero wa.GoModuleFunc = BuilderForWazero(slog.LevelDebug)
var InfoBasicForWazero wa.GoModuleFunc = BuilderForWazero(slog.LevelInfo)
var WarnBasicForWazero wa.GoModuleFunc = BuilderForWazero(slog.LevelWarn)
var ErrorBasicForWazero wa.GoModuleFunc = BuilderForWazero(slog.LevelError)

type HostMdlBuilder struct{ wazero.HostModuleBuilder }

func (b HostMdlBuilder) RegisterDebug() HostMdlBuilder {
	return HostMdlBuilder{
		HostModuleBuilder: b.
			HostModuleBuilder.
			NewFunctionBuilder().
			WithGoModuleFunction(
				DebugBasicForWazero,
				[]wa.ValueType{wa.ValueTypeI32, wa.ValueTypeI32},
				[]wa.ValueType{},
			).
			Export("io_slog_basic_debug"),
	}
}

func (b HostMdlBuilder) RegisterInfo() HostMdlBuilder {
	return HostMdlBuilder{
		HostModuleBuilder: b.
			HostModuleBuilder.
			NewFunctionBuilder().
			WithGoModuleFunction(
				InfoBasicForWazero,
				[]wa.ValueType{wa.ValueTypeI32, wa.ValueTypeI32},
				[]wa.ValueType{},
			).
			Export("io_slog_basic_info"),
	}
}

func (b HostMdlBuilder) RegisterWarn() HostMdlBuilder {
	return HostMdlBuilder{
		HostModuleBuilder: b.
			HostModuleBuilder.
			NewFunctionBuilder().
			WithGoModuleFunction(
				WarnBasicForWazero,
				[]wa.ValueType{wa.ValueTypeI32, wa.ValueTypeI32},
				[]wa.ValueType{},
			).
			Export("io_slog_basic_warn"),
	}
}

func (b HostMdlBuilder) RegisterError() HostMdlBuilder {
	return HostMdlBuilder{
		HostModuleBuilder: b.
			HostModuleBuilder.
			NewFunctionBuilder().
			WithGoModuleFunction(
				ErrorBasicForWazero,
				[]wa.ValueType{wa.ValueTypeI32, wa.ValueTypeI32},
				[]wa.ValueType{},
			).
			Export("io_slog_basic_error"),
	}
}

func (b HostMdlBuilder) RegisterAll() HostMdlBuilder {
	return b.
		RegisterDebug().
		RegisterInfo().
		RegisterWarn().
		RegisterError()
}

func (b HostMdlBuilder) Instantiate(ctx context.Context) error {
	_, err := b.HostModuleBuilder.Instantiate(ctx)
	return err
}
