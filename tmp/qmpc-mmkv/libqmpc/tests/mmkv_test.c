#include <libqmpc/common_function/cf12.h>
#include <libqmpc/common_function/ordinal_12.h>
#include <libqmpc/log.h>
#include <libqmpc/mmkv/dynamic.h>
#include <libqmpc/mmkv/reader.h>

#include <limits.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define CHECK(expr)                                                    \
  do {                                                                 \
    if (!(expr)) {                                                     \
      fprintf(stderr, "line %d: CHECK failed: %s\n", __LINE__, #expr); \
      return 1;                                                        \
    }                                                                  \
  } while (0)

typedef struct {
  const uint8_t* buf;
  size_t len;
  size_t pos;
} mem_stream_t;

static size_t mem_read(void* ctx, uint8_t* buffer, size_t len) {
  mem_stream_t* s = (mem_stream_t*)ctx;
  size_t remain = s->len - s->pos;
  size_t to_read = len < remain ? len : remain;
  if (to_read > 0) {
    memcpy(buffer, s->buf + s->pos, to_read);
    s->pos += to_read;
  }
  return to_read;
}

static bool mem_eof(void* ctx) {
  mem_stream_t* s = (mem_stream_t*)ctx;
  return s->pos >= s->len;
}

static int test_varint(void) {
  // Test valid single-byte varint: 0x01
  {
    uint8_t data[] = {0x01};
    mem_stream_t stream = {.buf = data, .len = sizeof(data)};
    qmpc_mmkv_reader_source_t src = {.ctx_ = &stream, .read_ = mem_read, .eof_ = mem_eof};
    qmpc_mmkv_reader_t r;
    qmpc_mmkv_reader_init(&r, &src);

    uint64_t val = 0;
    isize_t bytes_read = 0;
    CHECK(qmpc_mmkv_reader__read_u64(&r, &val, -1, &bytes_read));
    CHECK(val == 1);
    CHECK(bytes_read == 1);
  }

  // Test valid 10-byte varint for UINT64_MAX:
  // 9 bytes of 0xFF followed by 0x01
  {
    uint8_t data[10] = {0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x01};
    mem_stream_t stream = {.buf = data, .len = sizeof(data)};
    qmpc_mmkv_reader_source_t src = {.ctx_ = &stream, .read_ = mem_read, .eof_ = mem_eof};
    qmpc_mmkv_reader_t r;
    qmpc_mmkv_reader_init(&r, &src);

    uint64_t val = 0;
    isize_t bytes_read = 0;
    CHECK(qmpc_mmkv_reader__read_u64(&r, &val, -1, &bytes_read));
    CHECK(val == UINT64_MAX);
    CHECK(bytes_read == 10);
  }

  // Test malformed varint: 12 bytes of 0x80 (infinite varint attack)
  // Must return false without UB shift or crash
  {
    uint8_t data[12] = {0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80};
    mem_stream_t stream = {.buf = data, .len = sizeof(data)};
    qmpc_mmkv_reader_source_t src = {.ctx_ = &stream, .read_ = mem_read, .eof_ = mem_eof};
    qmpc_mmkv_reader_t r;
    qmpc_mmkv_reader_init(&r, &src);

    uint64_t val = 0;
    isize_t bytes_read = 0;
    CHECK(!qmpc_mmkv_reader__read_u64(&r, &val, -1, &bytes_read));
  }

  // Test 10th byte overflow (0x02 instead of 0x01)
  {
    uint8_t data[10] = {0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x02};
    mem_stream_t stream = {.buf = data, .len = sizeof(data)};
    qmpc_mmkv_reader_source_t src = {.ctx_ = &stream, .read_ = mem_read, .eof_ = mem_eof};
    qmpc_mmkv_reader_t r;
    qmpc_mmkv_reader_init(&r, &src);

    uint64_t val = 0;
    CHECK(!qmpc_mmkv_reader__read_u64(&r, &val, -1, NULL));
  }

  // Test multi-page string read (> 4096 bytes) to verify output pointer advancement across pages
  {
    const size_t payload_len = 9000;
    uint8_t* data = (uint8_t*)malloc(2 + payload_len);
    CHECK(data != NULL);
    // varint(9000): 9000 = 0x2328 -> (0x28 | 0x80), 0x46
    data[0] = (uint8_t)((payload_len & 0x7Fu) | 0x80u);
    data[1] = (uint8_t)(payload_len >> 7);
    for (size_t i = 0; i < payload_len; ++i) {
      data[2 + i] = (uint8_t)('A' + (i % 26));
    }

    mem_stream_t stream = {.buf = data, .len = 2 + payload_len};
    qmpc_mmkv_reader_source_t src = {.ctx_ = &stream, .read_ = mem_read, .eof_ = mem_eof};
    qmpc_mmkv_reader_t r;
    CHECK(qmpc_mmkv_reader_init(&r, &src));

    c_with(cstr out = cstr_init(), cstr_drop(&out)) {
      isize_t bytes_read = 0;
      CHECK(qmpc_mmkv_reader_read_string(&r, &out, -1, &bytes_read));
      CHECK(bytes_read == (isize_t)(2 + payload_len));
      CHECK(cstr_size(&out) == (isize_t)payload_len);
      CHECK(memcmp(cstr_str(&out), data + 2, payload_len) == 0);
      CHECK(qmpc_mmkv_reader_eof(&r));
    }
    free(data);
  }

  // Test oversized string length (PTRDIFF_MAX) fails cleanly without signed overflow
  {
    // Encode 9-byte varint >= PTRDIFF_MAX on 64-bit: 0xFF x 8 + 0x7F = 2^63 - 1
    uint8_t data[9] = {0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x7F};
    mem_stream_t stream = {.buf = data, .len = sizeof(data)};
    qmpc_mmkv_reader_source_t src = {.ctx_ = &stream, .read_ = mem_read, .eof_ = mem_eof};
    qmpc_mmkv_reader_t r;
    CHECK(qmpc_mmkv_reader_init(&r, &src));

    c_with(cstr out = cstr_init(), cstr_drop(&out)) {
      isize_t bytes_read = 123;
      CHECK(!qmpc_mmkv_reader_read_string(&r, &out, -1, &bytes_read));
      CHECK(bytes_read == 123);
    }
  }

  puts("MMKV Varint unit tests passed.");
  return 0;
}

static int test_robustness(void) {
  // Test NULL safety in string-to-enum functions
  CHECK(qmpc_logger_string_to_level(NULL) == (qmpc_logger_level_t)0);
  CHECK(qmpc_mmkv_key_method_from_str(NULL) == (qmpc_mmkv_key_method_t)0);

  // Test ordinal_12 robustness
  c_with(cstr name = cstr_init(), cstr_drop(&name)) {
    qmpc_mmkv_system_id_to_name(&name, NULL);
    CHECK(cstr_is_empty(&name));

    qmpc_mmkv_system_id_to_name(&name, "short");
    CHECK(cstr_is_empty(&name));

    // Test lowercase hex input (should convert to valid lowercase ASCII)
    qmpc_mmkv_system_id_to_name(&name, "0123456789abcdef0123456789abcdef");
    CHECK(!cstr_is_empty(&name));
    for (isize_t i = 0; i < cstr_size(&name); ++i) {
      char c = cstr_str(&name)[i];
      CHECK((unsigned char)c < 128);
    }
  }

  c_with(cstr key = cstr_init(), cstr_drop(&key)) {
    qmpc_mmkv_system_id_to_key(&key, NULL);
    CHECK(cstr_is_empty(&key));

    qmpc_mmkv_system_id_to_key(&key, "");
    CHECK(cstr_is_empty(&key));

    qmpc_mmkv_system_id_to_key(&key, "short");
    CHECK(cstr_size(&key) == 5);
    CHECK(strcmp(cstr_str(&key), "short") == 0);

    qmpc_mmkv_system_id_to_key(&key, "0123456789abcdef0123456789abcdef");
    CHECK(cstr_size(&key) == 16);
    CHECK(strcmp(cstr_str(&key), "0123456789abcdef") == 0);
  }

  // Test appdata helper NULL safety
  c_with(cstr path = qmpc_get_appdata_file_path(NULL), cstr_drop(&path)) { CHECK(cstr_is_empty(&path)); }

  // Test dynamic reader drop safety after failed init (zeroed vtable) and non-NUL-terminated csview path
  {
    const char non_nul_buf[] = {'n', 'o', 'n', '_', 'e', 'x', 'i', 's', 't', 'X'};
    csview non_nul_path = csview_from_n(non_nul_buf, sizeof(non_nul_buf) - 1);
    c_with(qmpc_mmkv_reader_dynamic_t dyn = {0}, qmpc_mmkv_reader_dynamic_drop(&dyn)) {
      CHECK(!qmpc_mmkv_reader_dynamic_init_from_file(&dyn, non_nul_path, csview_init()));
      CHECK(qmpc_mmkv_reader_dynamic_eof(&dyn));
      CHECK(qmpc_mmkv_reader_dynamic_size(&dyn) == 0);
    }
  }

  puts("Robustness unit tests passed.");
  return 0;
}

int main(int argc, char* argv[]) {
  if (argc == 2 && strcmp(argv[1], "varint") == 0) return test_varint();
  if (argc == 2 && strcmp(argv[1], "robustness") == 0) return test_robustness();
  CHECK(argc == 1);
  CHECK(test_varint() == 0);
  CHECK(test_robustness() == 0);
  return 0;
}

