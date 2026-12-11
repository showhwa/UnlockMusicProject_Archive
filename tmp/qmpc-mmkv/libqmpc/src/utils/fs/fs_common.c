#include <libqmpc/utils/fs.h>

#include <stc/cstr.h>

void qmpc_path_join(cstr* out, const char* segment) {
  if (!segment) return;
  if (segment[0] == QMPC_PATH_SEP_CHR) {
    cstr_assign(out, segment);
    return;
  }
  csview sv = cstr_sv(out);
  if (sv.size > 0 && sv.buf[sv.size - 1] != QMPC_PATH_SEP_CHR) {
    cstr_append_n(out, QMPC_PATH_SEP, 1);
  }

  cstr_append(out, segment);
}

csview qmpc_path_get_name(csview file_path) {
  if (file_path.size == 0 || !file_path.buf) {
    return csview_init();
  }

  const char* s = file_path.buf;
  const char* e = &file_path.buf[file_path.size];
  while (s < e) {
    if (e[-1] == QMPC_PATH_SEP_CHR) {
      return csview_from_n(e, file_path.size - (e - s));
    }
    e--;
  }

  return file_path;
}
