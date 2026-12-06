#include "libqmpc/log.h"
#include "libqmpc/utils/fs.h"
#include "libqmpc/utils/mmap.h"
#include "src/commands/common.h"
#include "src/commands.h"
#include "stc/cstr.h"

#include <libqmpc/darwin/udid.h>
#include <stc/types.h>

typedef struct {
  int failed_count;
  bool write_stdout;
  csview mmkv_dir;
  cstr output_name_base;
  int file_count;
  const char* filter;
  mmkv_reader_adapter_type_t adapter_type;
} qmpc_dump_callback_ctx_t;

static cstr qmpc_dump_get_output_file_name(qmpc_dump_callback_ctx_t* self) {
  cstr name = cstr_clone(self->output_name_base);
  if (!self->write_stdout && self->file_count != 0) {
    cstr_append_fmt(&name, "_%d", self->file_count);
  }
  return name;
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

static void dump_mmkv_udid_callback(void* ctx, struct csview udid) {
  qmpc_log_trace("%s: enter, udid=%.*s", __func__, (int)udid.size, udid.buf ? udid.buf : "");

  qmpc_dump_callback_ctx_t* self = (qmpc_dump_callback_ctx_t*)ctx;
  cstr mmkv_name = cstr_init();
  cstr mmkv_key = cstr_init();
  if (!qmpc_udid_to_mmkv(&mmkv_name, &mmkv_key, udid, QMPC_MAC_UDID_DB_EKEY)) {
    qmpc_log_warning("%s: failed to convert udid to mmkv: %.*s", __func__, (int)udid.size, udid.buf ? udid.buf : "");
    cstr_drop(&mmkv_key);
    cstr_drop(&mmkv_name);
    self->failed_count += 1;
    return;
  }

  cstr mmkv_path = qmpc_path_join_2(self->mmkv_dir, cstr_str(&mmkv_name));
  if (!qmpc_file_exists(cstr_sv(&mmkv_path))) {
    qmpc_log_verbose("%s: mmkv file missing: %s", __func__, cstr_str(&mmkv_path));
    cstr_drop(&mmkv_path);
    cstr_drop(&mmkv_key);
    cstr_drop(&mmkv_name);
    return;
  }

  cstr out_path = qmpc_dump_get_output_file_name(self);
  int rc =
      qmpc_mmkv_dump(cstr_str(&out_path), cstr_sv(&mmkv_path), cstr_sv(&mmkv_key), self->filter, self->adapter_type);
  if (rc != 0) {
    qmpc_log_warning("%s: failed to dump mmkv: %s", __func__, cstr_str(&out_path));
    self->failed_count += 1;
  } else {
    qmpc_log_info("%s: successfully dumped mmkv %s -> %s", __func__, cstr_str(&mmkv_name),
                  self->write_stdout ? "stdout" : cstr_str(&out_path));
  }
  self->file_count += 1;

  cstr_drop(&out_path);
  cstr_drop(&mmkv_path);
  cstr_drop(&mmkv_key);
  cstr_drop(&mmkv_name);
}

static void dump_mmkv_from_home(qmpc_dump_callback_ctx_t* result, csview home_dir) {
  cstr plist_path = qmpc_path_join_2(home_dir, "Library/Preferences/com.tencent.QQMusicMac.plist");
  if (!qmpc_file_exists(cstr_sv(&plist_path))) {
    qmpc_log_verbose("plist missing: %s", cstr_str(&plist_path));
    cstr_drop(&plist_path);
    return;
  }

  qmpc_mmap_t mmap = {0};
  if (!qmpc_mmap_init(&mmap, cstr_str(&plist_path))) {
    qmpc_log_error("failed to open plist: %s", cstr_str(&plist_path));
    cstr_drop(&plist_path);
    return;
  }

  qmpc_udid_enum_from_plist(mmap.data, mmap.size, dump_mmkv_udid_callback, result);
  qmpc_mmap_drop(&mmap);
  cstr_drop(&plist_path);
}

static int qmpc_command_dump_auto(const qmpc_command_args* args) {
  const char* output = args->output ? args->output : "-";
  bool write_stdout = output[0] == '-' && output[1] == '\0';
  qmpc_dump_callback_ctx_t ctx = {.failed_count = 0,
                                  .write_stdout = write_stdout,
                                  .mmkv_dir = csview_init(),
                                  .output_name_base = cstr_from(output),
                                  .file_count = 0,
                                  .filter = args->filter,
                                  .adapter_type = args->adapter_type};

  // Dump mmkv:
  //   v8: ignore for now, most user already moved to v10.
  //  v10: Find plist and then enumerate all udid it finds.

  cstr home_dir = cstr_init();
  if (!qmpc_path_get_home_dir(&home_dir)) {
    qmpc_log_error("failed to get home dir");
    cstr_drop(&home_dir);
    cstr_drop(&ctx.output_name_base);
    return 1;
  }

  cstr home_sandboxed = qmpc_path_join_2(cstr_sv(&home_dir), "Library/Containers/com.tencent.QQMusicMac/Data");
  cstr mmkv_dir = qmpc_path_join_2(cstr_sv(&home_sandboxed), "Library/Application Support/QQMusicMac/iData");

  ctx.mmkv_dir = cstr_sv(&mmkv_dir);
  dump_mmkv_from_home(&ctx, cstr_sv(&home_dir));
  dump_mmkv_from_home(&ctx, cstr_sv(&home_sandboxed));

  cstr_drop(&mmkv_dir);
  cstr_drop(&home_sandboxed);
  cstr_drop(&home_dir);

  if (ctx.failed_count) {
    qmpc_log_warning("Dump completed, %d/%d mmkv failed to dump.", ctx.failed_count, ctx.file_count);
  } else {
    qmpc_log_info("Dump completed successfully, %d mmkv %s dumped.", ctx.file_count,
                  ctx.file_count == 1 ? "file" : "files");
  }

  cstr_drop(&ctx.output_name_base);

  return ctx.failed_count;
}

int qmpc_command_dump(const qmpc_command_args* args) {
  // Auto-mode derives keys from plist UDIDs and cannot target an arbitrary -i path, so -i without -k opens plaintext
  // (like Linux).
  if (args->input) {
    return qmpc_command_dump_user_specified(args);
  }

  return qmpc_command_dump_auto(args);
}
