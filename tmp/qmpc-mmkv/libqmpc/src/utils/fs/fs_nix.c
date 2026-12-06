#include "libqmpc/utils/fs.h"

#include <stc/cstr.h>

#include <pwd.h>
#include <stdlib.h>
#include <unistd.h>
#include <sys/stat.h>

FILE* fopen_u8_sv(csview path, const char* mode) {
  if (!path.buf || path.size <= 0 || !mode || !mode[0]) return NULL;
  FILE* fp = NULL;
  c_with(cstr p = cstr_from_sv(path), cstr_drop(&p)) fp = fopen(cstr_str(&p), mode);
  return fp;
}

bool qmpc_path_get_home_dir(cstr* out) {
  if (!out) return false;
  const char* home = getenv("HOME");
  if (home && home[0]) {
    cstr_assign(out, home);
    return true;
  }
  struct passwd* pw = getpwuid(getuid());
  if (pw && pw->pw_dir && pw->pw_dir[0]) {
    cstr_assign(out, pw->pw_dir);
    return true;
  }
  return false;
}

bool qmpc_file_exists(csview file_path) {
  if (!file_path.buf || file_path.size <= 0) return false;
  struct stat st = {};
  bool ok = false;
  c_with(cstr p = cstr_from_sv(file_path), cstr_drop(&p)) {
    ok = stat(cstr_str(&p), &st) == 0 && !S_ISDIR(st.st_mode);
  }
  return ok;
}

bool qmpc_dir_exists(csview file_path) {
  if (!file_path.buf || file_path.size <= 0) return false;
  struct stat st = {};
  bool ok = false;
  c_with(cstr p = cstr_from_sv(file_path), cstr_drop(&p)) {
    ok = stat(cstr_str(&p), &st) == 0 && S_ISDIR(st.st_mode);
  }
  return ok;
}
