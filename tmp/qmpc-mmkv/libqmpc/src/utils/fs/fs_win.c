#include "libqmpc/utils/fs.h"
#include "libqmpc/utils/wstr.h"

#include <fileapi.h>
#include <stc/cstr.h>
#include <stdlib.h>

bool qmpc_path_get_home_dir(cstr* out) {
  DWORD len = GetEnvironmentVariableW(L"USERPROFILE", NULL, 0);
  if (len == 0) return false;

  bool ok = false;
  c_with(vec_wstr buf = vec_wstr_init(), vec_wstr_drop(&buf)) {
    if (!vec_wstr_resize(&buf, (isize_t)len, 0)) continue;

    DWORD written = GetEnvironmentVariableW(L"USERPROFILE", vec_wstr_at_mut(&buf, 0), len);
    if (written == 0 || written >= len) continue;

    cstr utf8 = qmpc_wstr2utf8(vec_wstr_at(&buf, 0), (isize_t)written);
    if (cstr_is_empty(&utf8)) continue;

    cstr_take(out, utf8);
    ok = true;
  }
  return ok;
}

FILE* fopen_u8_sv(csview path, const char* mode) {
  if (!path.buf || path.size <= 0 || !mode || !mode[0]) return NULL;
  FILE* fp = NULL;

  c_with(vec_wstr p = qmpc_utf82wstr(path), vec_wstr_drop(&p)) {
    c_with(vec_wstr m = qmpc_utf82wstr(csview_from(mode)), vec_wstr_drop(&m)) {
      if (vec_wstr_size(&p) > 0 && vec_wstr_size(&m) > 0) {
        fp = _wfopen(vec_wstr_at(&p, 0), vec_wstr_at(&m, 0));
      }
    }
  }

  return fp;
}

HANDLE CreateFileU8_sv(csview path, DWORD desired_access, DWORD share_mode, LPSECURITY_ATTRIBUTES security_attributes,
                       DWORD creation_disposition, DWORD flags_and_attributes, HANDLE template_file) {
  if (!path.buf || path.size <= 0) {
    SetLastError(ERROR_INVALID_PARAMETER);
    return INVALID_HANDLE_VALUE;
  }
  HANDLE h = INVALID_HANDLE_VALUE;
  c_with(vec_wstr p = qmpc_utf82wstr(path), vec_wstr_drop(&p)) {
    if (vec_wstr_size(&p) > 0) {
      h = CreateFileW(vec_wstr_at(&p, 0), desired_access, share_mode, security_attributes, creation_disposition,
                      flags_and_attributes, template_file);
    }
  }
  return h;
}

static inline DWORD GetFileAttributesU8(csview file_path) {
  if (!file_path.buf || file_path.size <= 0) return INVALID_FILE_ATTRIBUTES;
  DWORD dwAttrib = INVALID_FILE_ATTRIBUTES;
  c_with(vec_wstr p = qmpc_utf82wstr(file_path), vec_wstr_drop(&p)) {
    if (vec_wstr_size(&p) > 0) {
      dwAttrib = GetFileAttributesW(vec_wstr_at(&p, 0));
    }
  }
  return dwAttrib;
}

bool qmpc_file_exists(csview file_path) {
  DWORD dwAttrib = GetFileAttributesU8(file_path);
  return (dwAttrib != INVALID_FILE_ATTRIBUTES && !(dwAttrib & FILE_ATTRIBUTE_DIRECTORY));
}

bool qmpc_dir_exists(csview file_path) {
  DWORD dwAttrib = GetFileAttributesU8(file_path);
  return (dwAttrib != INVALID_FILE_ATTRIBUTES && (dwAttrib & FILE_ATTRIBUTE_DIRECTORY));
}
