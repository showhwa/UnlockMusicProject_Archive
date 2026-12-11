#include "commands/darwin/discovery.h"
#include <libqmpc/log.h>
#include <libqmpc/utils/fs.h>
#include "src/commands.h"
#include <stc/cstr.h>

#include <libqmpc/darwin/udid.h>
#include <stc/types.h>

#define FMT_QUOTED_TEXT "\"%s\""

typedef struct {
  int count;
  qmpc_darwin_mmkv_discovery_t* inst;
} qmpc_sysid_ctx_t;

static void dump_mmkv_udid_callback(void* ctx, struct csview udid) {
  qmpc_log_trace("%s: enter, udid=%.*s", __func__, (int)udid.size, udid.buf ? udid.buf : "");

  qmpc_sysid_ctx_t* self = (qmpc_sysid_ctx_t*)ctx;
  cstr mmkv_path = cstr_init();
  cstr mmkv_key = cstr_init();
  if (!qmpc_darwin_mmkv_discovery_udid_to_mmkv(self->inst, &mmkv_path, &mmkv_key, udid)) {
    qmpc_log_warning("%s: failed to convert udid to mmkv: %.*s", __func__, (int)udid.size, udid.buf ? udid.buf : "");
    cstr_drop(&mmkv_key);
    cstr_drop(&mmkv_path);
    return;
  }

  if (!qmpc_file_exists(cstr_sv(&mmkv_path))) {
    qmpc_log_verbose("%s: mmkv file missing: %s", __func__, cstr_str(&mmkv_path));
    cstr_drop(&mmkv_path);
    cstr_drop(&mmkv_key);
    return;
  }

  csview mmkv_name = qmpc_path_get_name(cstr_sv(&mmkv_path));
  qmpc_log_info(
      "  - mmkv: \"%.*s\"\n"
      "    key: \"%.*s\"",
      (int)mmkv_name.size, mmkv_name.buf, (int)cstr_size(&mmkv_key), cstr_str(&mmkv_key));
  self->count++;
  cstr_drop(&mmkv_path);
  cstr_drop(&mmkv_key);
}

int qmpc_command_system_id([[maybe_unused]] const qmpc_command_args* args) {
  qmpc_log_info("System Property:");
  qmpc_log_info("  system: " FMT_QUOTED_TEXT, "darwin");

  qmpc_darwin_mmkv_discovery_t qmpc_darwin_mmkv = {0};
  if (!qmpc_darwin_mmkv_discovery_default(&qmpc_darwin_mmkv)) {
    qmpc_log_error("%s: failed to init mmkv discovery", __func__);
    return 1;
  }

  qmpc_log_info("  mmkv-dir: " FMT_QUOTED_TEXT, cstr_str(&qmpc_darwin_mmkv.mmkv_dir));
  qmpc_sysid_ctx_t ctx = {.count = 0, .inst = &qmpc_darwin_mmkv};
  qmpc_darwin_mmkv_discovery_enum_udid(&qmpc_darwin_mmkv, dump_mmkv_udid_callback, &ctx);
  qmpc_log_info("found %d mmkv %s", ctx.count, ctx.count == 1 ? "file" : "files");
  qmpc_darwin_mmkv_discovery_drop(&qmpc_darwin_mmkv);

  return 0;
}
