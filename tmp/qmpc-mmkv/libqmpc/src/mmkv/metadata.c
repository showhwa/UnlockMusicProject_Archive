#include <libqmpc/mmkv/metadata.h>
#include <libqmpc/log.h>
#include <libqmpc/utils/fs.h>

#include <stc/cstr.h>
#include <string.h>

bool qmpc_mmkv_load_metadata(qmpc_mmkv_crc_hdr_t* hdr, csview file_path) {
  memset(hdr, 0, sizeof(*hdr));
  if (!file_path.buf || file_path.size == 0 || file_path.size > PTRDIFF_MAX - 4) return false;

  bool ok = false;
  c_with(cstr metadata_path = cstr_from_sv(file_path), cstr_drop(&metadata_path)) {
    cstr_append_n(&metadata_path, ".crc", 4);
    FILE* fp = fopen_u8_sv(cstr_sv(&metadata_path), "rb");
    if (fp != NULL) {
      ok = fread(hdr, sizeof(*hdr), 1, fp) == 1;
      if (!ok) {
        qmpc_log_verbose("load_mmkv_metadata: fread(%s) failed", cstr_str(&metadata_path));
      }
      fclose(fp);
    } else {
      qmpc_log_verbose("load_mmkv_metadata: fopen(%s) failed", cstr_str(&metadata_path));
    }
  }
  return ok;
}
