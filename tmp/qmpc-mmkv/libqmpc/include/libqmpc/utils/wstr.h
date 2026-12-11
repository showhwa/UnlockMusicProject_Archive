#pragma once

#include <limits.h>
#include <wchar.h>
#include <windows.h>

#include <stc/csview.h>
#include <stc/cstr.h>

#define i_type vec_wstr, wchar_t
#include <stc/vec.h>

inline static vec_wstr qmpc_utf82wstr(csview s) {
  if (s.size < 0 || s.size > INT_MAX || (s.size > 0 && !s.buf)) {
    return vec_wstr_init();
  }
  vec_wstr buf = vec_wstr_init();
  if (s.size == 0) {
    (void)vec_wstr_resize(&buf, 1, 0);
    return buf;
  }
  int len = MultiByteToWideChar(CP_UTF8, 0, s.buf, (int)s.size, NULL, 0);
  if (len <= 0 || len == INT_MAX) {
    return buf;
  }
  if (!vec_wstr_resize(&buf, (isize_t)len + 1, 0)) {
    return buf;
  }
  int written = MultiByteToWideChar(CP_UTF8, 0, s.buf, (int)s.size, vec_wstr_at_mut(&buf, 0), len);
  if (written <= 0) {
    vec_wstr_drop(&buf);
    return vec_wstr_init();
  }
  if (written < len) {
    vec_wstr_resize(&buf, (isize_t)written + 1, 0);
  }
  *vec_wstr_at_mut(&buf, written) = L'\0';
  return buf;
}

/**
 * Convert a wide string to a UTF-8 `cstr`.
 * @param wstr The wide string to convert.
 * @param len The length of the wide string. Use -1 to automatically determine the length.
 * @return The UTF-8 stored in a `cstr`.
 */
inline static cstr qmpc_wstr2utf8(const wchar_t* wstr, isize_t len) {
  if (!wstr) return cstr_init();
  if (len < 0) {
    size_t wlen = wcslen(wstr);
    if (wlen > (size_t)INT_MAX) return cstr_init();
    len = (isize_t)wlen;
  } else if (len > INT_MAX) {
    return cstr_init();
  }
  if (len == 0) return cstr_init();

  int ansi_len = WideCharToMultiByte(CP_UTF8, 0, wstr, (int)len, NULL, 0, NULL, NULL);
  if (ansi_len <= 0) return cstr_init();

  cstr buf = cstr_init();
  char* out = cstr_resize(&buf, (isize_t)ansi_len, 0);
  if (!out) return cstr_init();

  int written = WideCharToMultiByte(CP_UTF8, 0, wstr, (int)len, out, ansi_len, NULL, NULL);
  if (written <= 0) {
    cstr_drop(&buf);
    return cstr_init();
  }
  if (written < ansi_len) {
    cstr_resize(&buf, (isize_t)written, 0);
  }
  return buf;
}
