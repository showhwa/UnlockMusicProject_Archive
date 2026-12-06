#include "commands/common.h"
#include "src/commands.h"
#include "src/utils/file_writer.h"

#include <libqmpc/common_function/cf12.h>
#include <libqmpc/mmkv/cipher.h>
#include <libqmpc/mmkv/reader.h>

#include <stc/cstr.h>

#include <unistd.h>

int qmpc_command_dump(const qmpc_command_args* args) {
  int rc = 0;

  c_with(cstr mmkv_path = cstr_init(), cstr_drop(&mmkv_path)) {
    c_with(cstr mmkv_key = cstr_init(), cstr_drop(&mmkv_key)) {
      // Prioritize command line arguments over cf12.
      if (args->input && args->key) {
        cstr_assign(&mmkv_key, args->key);
        cstr_assign(&mmkv_path, args->input);
      } else {
        c_with(qmpc_cf12_t cf12 = {}, qmpc_cf12_drop(&cf12)) {
          qmpc_cf12_init(&cf12);
          if (!qmpc_cf12_get(&cf12, args->mmkv_key_method)) {
            rc = 6;
            qmpc_log_error("Failed to get cf12");
            continue;
          }

          cstr_assign_sv(&mmkv_key, args->key ? csview_from(args->key) : cstr_sv(&cf12.mmkv_key));
          cstr_assign_sv(&mmkv_path, args->input ? csview_from(args->input) : cstr_sv(&cf12.mmkv_path));
        }  // cf12_t cf12
        if (rc) continue;
      }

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
