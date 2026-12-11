#pragma once

#include <stc/cstr.h>
#include <stc/csview.h>
#include <stdio.h>

#include <libqmpc/platform.h>
#include <libqmpc/export.h>

#ifdef QMPC_PLATFORM_WINDOWS
#include <windows.h>

#define QMPC_PATH_SEP_CHR '\\'
#define QMPC_PATH_SEP "\\"
#else
#define QMPC_PATH_SEP_CHR '/'
#define QMPC_PATH_SEP "/"
#endif

FILE* fopen_u8_sv(csview path, const char* mode);
inline static FILE* fopen_u8(const char* path, const char* mode) {
  if (!path || !mode) return NULL;
  return fopen_u8_sv(csview_from(path), mode);
}

#ifdef QMPC_PLATFORM_WINDOWS
HANDLE CreateFileU8_sv(csview path, DWORD desired_access, DWORD share_mode, LPSECURITY_ATTRIBUTES security_attributes,
                       DWORD creation_disposition, DWORD flags_and_attributes, HANDLE template_file);
inline static HANDLE CreateFileU8(const char* path, DWORD desired_access, DWORD share_mode,
                                  LPSECURITY_ATTRIBUTES security_attributes, DWORD creation_disposition,
                                  DWORD flags_and_attributes, HANDLE template_file) {
  if (!path) {
    SetLastError(ERROR_INVALID_PARAMETER);
    return INVALID_HANDLE_VALUE;
  }
  return CreateFileU8_sv(csview_from(path), desired_access, share_mode, security_attributes, creation_disposition,
                         flags_and_attributes, template_file);
}
#endif

QMPC_API csview qmpc_path_get_name(csview file_path);
QMPC_API bool qmpc_path_get_home_dir(cstr* out);
QMPC_API void qmpc_path_join(cstr* out, const char* segment);

static inline cstr qmpc_path_join_2(csview base, const char* segment) {
  cstr out = cstr_init();
  if (base.buf && base.size > 0) {
    cstr_assign_sv(&out, base);
  }
  qmpc_path_join(&out, segment);
  return out;
}

QMPC_API bool qmpc_file_exists(csview file_path);
QMPC_API bool qmpc_dir_exists(csview file_path);
