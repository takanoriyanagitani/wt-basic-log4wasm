(module

	(import "env" "io_slog_basic_debug"
		(func $io_slog_basic_debug (param i32 i32)))

	(import "env" "io_slog_basic_info"
		(func $io_slog_basic_info (param i32 i32)))

	(import "env" "io_slog_basic_warn"
		(func $io_slog_basic_warn (param i32 i32)))

	(import "env" "io_slog_basic_error"
		(func $io_slog_basic_error (param i32 i32)))

	(memory 2)

	(data (i32.const 0x0001_0000) "starting...")
	(data (i32.const 0x0001_1000) "started.")
	(data (i32.const 0x0001_2000) "this is demo.")
	(data (i32.const 0x0001_3000) "THIS IS DEMO!")

	(global $DEBUG_PTR i32 (i32.const 0x0001_0000))
	(global $INFO_PTR  i32 (i32.const 0x0001_1000))
	(global $WARN_PTR  i32 (i32.const 0x0001_2000))
	(global $ERROR_PTR i32 (i32.const 0x0001_3000))

	(func $strlen256 (param $ptr i32) (result i32)
		(local $cnt i32)
		(local $current i32)

		(local $val i32)

		i32.const 0		local.set $cnt
		local.get $ptr local.set $current

		loop
			local.get $current i32.load8_u local.tee $val
			i32.eqz if
				local.get $cnt return
			end

			local.get $cnt i32.const 1 i32.add local.set $cnt
			local.get $current i32.const 1 i32.add local.set $current

			local.get $cnt i32.const 256 i32.lt_u br_if 0
		end

		local.get $cnt
	)

	(func $io_main (export "io_main")
		(local $debug_len i32)
		(local $info_len i32)
		(local $warn_len i32)
		(local $error_len i32)

		global.get $DEBUG_PTR call $strlen256 local.set $debug_len
		global.get $INFO_PTR  call $strlen256 local.set $info_len
		global.get $WARN_PTR  call $strlen256 local.set $warn_len
		global.get $ERROR_PTR call $strlen256 local.set $error_len

		global.get $DEBUG_PTR local.get $debug_len call $io_slog_basic_debug
		global.get $INFO_PTR  local.get $info_len  call $io_slog_basic_info
		global.get $WARN_PTR  local.get $warn_len  call $io_slog_basic_warn
		global.get $ERROR_PTR local.get $error_len call $io_slog_basic_error
	)

)
