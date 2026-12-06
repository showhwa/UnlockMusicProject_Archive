#include "src/commands/common.h"
#include "src/commands.h"

int qmpc_command_dump(const qmpc_command_args* args) {
  if (!args->input) {
    qmpc_log_error("Input path is required (auto fetch not available in Linux)");
    return 1;
  }

  int rc = 0;

  c_with(cstr mmkv_path = cstr_init(), cstr_drop(&mmkv_path)) {
    c_with(cstr mmkv_key = cstr_init(), cstr_drop(&mmkv_key)) {
      cstr_assign(&mmkv_path, args->input);
      if (args->key) cstr_assign(&mmkv_key, args->key);

      rc = qmpc_mmkv_dump(args->output, cstr_sv(&mmkv_path), cstr_sv(&mmkv_key), args->filter, args->adapter_type);
    }  // cstr input_path
  }  // cstr key

  if (rc == 0) {
    qmpc_log_info("Dump completed successfully.");
  } else {
    qmpc_log_error("Dump completed with error (code=%d).", rc);
  }

  return rc;
}
