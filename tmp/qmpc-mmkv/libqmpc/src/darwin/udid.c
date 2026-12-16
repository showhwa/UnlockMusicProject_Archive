#include <assert.h>
#include <libqmpc/darwin/udid.h>
#include <libqmpc/utils/hex.h>
#include <libqmpc/crypto/caesar.h>

#include <md5.h>
#include <stc/csview.h>
#include <stc/cstr.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>

static inline bool is_valid_udid_char(char c) { return ('0' <= c && c <= '9') || ('a' <= c && c <= 'f'); }
static inline bool is_udid_hex_string(const char* p) {
  for (const char* end = p + QMPC_MAC_UDID_LEN; p < end; p++) {
    if (!is_valid_udid_char(*p)) return false;
  }
  return true;
}
static inline bool is_udid_pattern(const uint8_t* p) {
  static const uint8_t pattern[3] = {0x5F, 0x10, 0x28};
  return memcmp(p, pattern, sizeof(pattern)) == 0 && is_udid_hex_string((const char*)(&p[3]));
}

size_t qmpc_udid_enum_from_plist(const uint8_t* plist, size_t len, qmpc_udid_enum_callback_t* callback, void* ctx) {
  if (!plist || !callback || len < 3 + QMPC_MAC_UDID_LEN) return 0;

  size_t result = 0;

  // udid format = "5F 10 28" + 40 hex chars
  const uint8_t* last = plist + len - (3 + QMPC_MAC_UDID_LEN);

  for (const uint8_t* p = plist; p <= last; p++) {
    if (is_udid_pattern(p)) {
      result++;
      callback(ctx, csview_from_n((const char*)(p + 3), QMPC_MAC_UDID_LEN));
    }
  }

  return result;
}

bool qmpc_udid_to_mmkv(cstr* name, cstr* key, const csview udid, uint32_t db) {
  if (!udid.buf || udid.size != QMPC_MAC_UDID_LEN || !is_udid_hex_string(udid.buf) || !name || !key) {
    return false;
  }

  char s1[QMPC_MAC_UDID_LEN];
  memcpy(s1, udid.buf, QMPC_MAC_UDID_LEN);
  caesar(s1, QMPC_MAC_UDID_LEN, (int)(db + 3));

  // mmkv name
  uint64_t i1 = 0;
  if (!qmpc_hex_sv_to_u64(&i1, csview_subview(udid, 5, 2))) return false;
  int i2 = 5 + (uint32_t)(i1 + db) % 4;  // take 5-9 chars
  cstr_assign_n(name, s1, i2);

  // mmkv key
  uint32_t i3 = db + 0xa546;
  char s3[5] = {0};
  snprintf(s3, sizeof(s3), "%04x", i3);
  MD5Context md5_ctx = {0};
  md5Init(&md5_ctx);
  md5Update(&md5_ctx, udid.buf, QMPC_MAC_UDID_LEN);
  md5Update(&md5_ctx, s3, 4);
  md5Finalize(&md5_ctx);
  // first 16 char lower-case hex of md5 digest is the key
  qmpc_hex_from_data_lower(key, md5_ctx.digest, 8);

  return true;
}
