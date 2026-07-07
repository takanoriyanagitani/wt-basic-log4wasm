package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	sb "github.com/takanoriyanagitani/wt-basic-log4wasm/impure/log/slog"
	"github.com/tetratelabs/wazero"
	wa "github.com/tetratelabs/wazero/api"
)

func sub(ctx context.Context) error {
	sb.SetLevel(slog.LevelDebug)

	var wrtm wazero.Runtime = wazero.NewRuntime(ctx)
	defer wrtm.Close(ctx)

	var whmb wazero.HostModuleBuilder = wrtm.NewHostModuleBuilder("env")

	var err error = sb.HostMdlBuilder{HostModuleBuilder: whmb}.
		RegisterAll().
		Instantiate(ctx)
	if nil != err {
		return err
	}

	var wpath string = os.Getenv("ENV_WASM_PATH")

	wbytes, err := os.ReadFile(wpath)
	if nil != err {
		return err
	}

	mdl, err := wrtm.Instantiate(ctx, wbytes)
	if nil != err {
		return err
	}

	var imain wa.Function = mdl.ExportedFunction("io_main")
	if nil == imain {
		panic("invalid wasm: no io_main found")
	}

	_, err = imain.Call(ctx)

	return err
}

func main() {
	err := sub(context.Background())
	if nil != err {
		log.Printf("%v\n", err)
	}
}
