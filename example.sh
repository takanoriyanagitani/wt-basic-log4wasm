#!/bin/bash

wsm=./opt.wasm
wsm=./log4wasm.wasm

ENV_WASM_PATH="${wsm}" ./cmd/blog4wasm/blog4wasm
