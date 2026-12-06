#pragma once

#include <stc/cstr.h>
#include <stc/csview.h>

#include <stdint.h>
#include <stddef.h>

static inline void qmpc_hex_from_data_ex(cstr* out, const char* hex_chars, const void* data, isize_t len) {
  if (!out || !hex_chars) return;
  if (len <= 0 || !data || len > PTRDIFF_MAX / 2) {
    cstr_clear(out);
    return;
  }
  const uint8_t* p = (const uint8_t*)data;
  uint8_t* out_p = (uint8_t*)cstr_resize(out, len * 2, 0);
  if (!out_p) return;
  for (isize_t i = 0; i < len; i++) {
    *out_p++ = (uint8_t)hex_chars[p[i] >> 4];
    *out_p++ = (uint8_t)hex_chars[p[i] & 0x0f];
  }
}

/**
 * Convert a binary data to a hex string in lowercase.
 *
 * @param[in] data The input data.
 * @param[in] len The length of the input data.
 * @return The hex string.
 */
static inline void qmpc_hex_from_data_lower(cstr* out, const void* data, isize_t len) {
  const char hex_chars[] = "0123456789abcdef";
  qmpc_hex_from_data_ex(out, hex_chars, data, len);
}

/**
 * Convert a binary data to a hex string in uppercase.
 *
 * @param[in] data The input data.
 * @param[in] len The length of the input data.
 * @return The hex string.
 */
static inline void qmpc_hex_from_data_upper(cstr* out, const void* data, isize_t len) {
  const char hex_chars[] = "0123456789ABCDEF";
  qmpc_hex_from_data_ex(out, hex_chars, data, len);
}

static inline uint8_t qmpc_hex_parse_hex_char(char c) {
  if ('0' <= c && c <= '9') return c - '0';
  if ('a' <= c && c <= 'f') return c - 'a' + 10;
  if ('A' <= c && c <= 'F') return c - 'A' + 10;
  return 0xff;
}

static inline bool qmpc_hex_sv_to_u64(uint64_t* out, csview sv) {
  if (!out) return false;
  if (!sv.buf || sv.size <= 0) {
    *out = 0;
    return false;
  }

  uint64_t val = 0;
  for (isize_t i = 0; i < sv.size; i++) {
    uint8_t digit = qmpc_hex_parse_hex_char(sv.buf[i]);
    if (digit == 0xff || val > (UINT64_MAX >> 4)) {
      *out = 0;
      return false;
    }
    val = (val << 4) | digit;
  }

  *out = val;
  return true;
}

static inline bool qmpc_hex_str_to_u64(uint64_t* out, const char* str) {
  if (!out) return false;
  if (!str) {
    *out = 0;
    return false;
  }
  return qmpc_hex_sv_to_u64(out, csview_from(str));
}
