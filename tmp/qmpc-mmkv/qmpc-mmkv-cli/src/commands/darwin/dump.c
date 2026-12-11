#include "commands/darwin/discovery.h"
#include <libqmpc/log.h>
#include <libqmpc/utils/fs.h>

#include <stc/cstr.h>

#include "src/commands/common.h"
#include "src/commands.h"

typedef struct {
  qmpc_darwin_mmkv_discovery_t mmkv;
  int failed_count;
  bool write_stdout;
  cstr output_name_base;
  int file_count;
  const char* filter;
  mmkv_reader_adapter_type_t adapter_type;
} qmpc_darwin_dump_ctx_t;

static cstr qmpc_darwin_dump_get_output_file_name(qmpc_darwin_dump_ctx_t* self) {
  cstr name = cstr_clone(self->output_name_base);
  if (!self->write_stdout && self->file_count != 0) {
    cstr_append_fmt(&name, "_%d", self->file_count);
  }
  return name;
}

static void qmpc_darwin_dump_udid_callback(void* ctx, struct csview udid) {
  qmpc_log_trace("%s: enter, udid=%.*s", __func__, (int)udid.size, udid.buf ? udid.buf : "");

  qmpc_darwin_dump_ctx_t* self = (qmpc_darwin_dump_ctx_t*)ctx;
  cstr mmkv_path = cstr_init();
  cstr mmkv_key = cstr_init();
  if (!qmpc_darwin_mmkv_discovery_udid_to_mmkv(&self->mmkv, &mmkv_path, &mmkv_key, udid)) {
    qmpc_log_warning("%s: failed to convert udid to mmkv: %.*s", __func__, (int)udid.size, udid.buf ? udid.buf : "");
    cstr_drop(&mmkv_key);
    cstr_drop(&mmkv_path);
    self->failed_count += 1;
    return;
  }

  cstr out_path = qmpc_darwin_dump_get_output_file_name(self);
  int rc =
      qmpc_mmkv_dump(cstr_str(&out_path), cstr_sv(&mmkv_path), cstr_sv(&mmkv_key), self->filter, self->adapter_type);
  if (rc != 0) {
    qmpc_log_warning("%s: failed to dump mmkv: %s", __func__, cstr_str(&out_path));
    self->failed_count += 1;
  } else {
    csview file_name = qmpc_path_get_name(cstr_sv(&mmkv_path));
    qmpc_log_info("%s: successfully dumped mmkv %.*s -> %s", __func__, (int)file_name.size, file_name.buf,
                  self->write_stdout ? "stdout" : cstr_str(&out_path));
  }
  self->file_count += 1;

  cstr_drop(&out_path);
  cstr_drop(&mmkv_path);
  cstr_drop(&mmkv_key);
}

static int qmpc_command_dump_auto(const qmpc_command_args* args) {
  const char* output = args->output ? args->output : "-";
  bool write_stdout = output[0] == '-' && output[1] == '\0';
  qmpc_darwin_dump_ctx_t ctx = {.mmkv = {},
                                .failed_count = 0,
                                .write_stdout = write_stdout,
                                .output_name_base = cstr_from(output),
                                .file_count = 0,
                                .filter = args->filter,
                                .adapter_type = args->adapter_type};

  if (!qmpc_darwin_mmkv_discovery_default(&ctx.mmkv)) {
    qmpc_log_error("%s: failed to init mmkv discovery", __func__);
    return 1;
  }

  qmpc_darwin_mmkv_discovery_enum_udid(&ctx.mmkv, qmpc_darwin_dump_udid_callback, &ctx);
  qmpc_darwin_mmkv_discovery_drop(&ctx.mmkv);
  cstr_drop(&ctx.output_name_base);

  if (ctx.failed_count) {
    qmpc_log_warning("Dump completed, %d/%d mmkv failed to dump.", ctx.failed_count, ctx.file_count);
  } else {
    qmpc_log_info("Dump completed successfully, %d mmkv %s dumped.", ctx.file_count,
                  ctx.file_count == 1 ? "file" : "files");
  }

  return ctx.failed_count;
}

static int qmpc_command_dump_user_specified(const qmpc_command_args* args) {
  if (!args->input) {
    qmpc_log_error("Input path is required.");
    return 1;
  }

  int rc = 0;

  qmpc_log_verbose("using supplied mmkv path/key.");

  c_with(cstr mmkv_path = cstr_init(), cstr_drop(&mmkv_path)) {
    c_with(cstr mmkv_key = cstr_init(), cstr_drop(&mmkv_key)) {
      cstr_assign(&mmkv_path, args->input);
      if (args->key) cstr_assign(&mmkv_key, args->key);

      rc = qmpc_mmkv_dump(args->output, cstr_sv(&mmkv_path), cstr_sv(&mmkv_key), args->filter, args->adapter_type);
    }  // cstr input_path
  }  // cstr key

  if (rc == 0) {
    qmpc_log_info("Dump completed successfully (user specified file).");
  } else {
    qmpc_log_error("Dump completed with error (code=%d).", rc);
  }
  return rc;
}

int qmpc_command_dump(const qmpc_command_args* args) {
  // Auto-mode derives keys from plist UDIDs and cannot target an arbitrary -i path, so -i without -k opens plaintext
  // (like Linux).
  if (args->input) {
    return qmpc_command_dump_user_specified(args);
  }

  return qmpc_command_dump_auto(args);
}
