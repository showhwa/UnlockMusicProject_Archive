#include <libqmpc/mmkv/reader.h>
#include <stc/cstr.h>

#include <stdint.h>
#include <stdio.h>
#include <string.h>

#include "utils/mmkv_reader_adapter.h"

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

static size_t varint_len(uint64_t v) {
  size_t len = 1;
  while (v >= 0x80) {
    v >>= 7;
    len++;
  }
  return len;
}

static void append_varint(cstr* out, uint64_t v) {
  while (v >= 0x80) {
    char b = (char)((v & 0x7Fu) | 0x80u);
    cstr_append_n(out, &b, 1);
    v >>= 7;
  }
  char b = (char)v;
  cstr_append_n(out, &b, 1);
}

static void append_mmkv_entry(cstr* out, const char* key, const char* value) {
  size_t key_len = strlen(key);
  append_varint(out, key_len);
  if (key_len > 0) {
    cstr_append_n(out, key, (isize_t)key_len);
  }

  if (value == NULL) {
    append_varint(out, 0);
    return;
  }

  size_t val_len = strlen(value);
  size_t inner_len = varint_len(val_len) + val_len;
  append_varint(out, inner_len);
  append_varint(out, val_len);
  if (val_len > 0) {
    cstr_append_n(out, value, (isize_t)val_len);
  }
}

static int run_plaintext_pipe(const cstr* input, const char* filter, cstr* output) {
  static const char* const kTempPath = "mmkv_reader_adapter_test.tmp";
  cstr_clear(output);

  FILE* fp = fopen(kTempPath, "wb+");
  CHECK(fp != NULL);

  mem_stream_t stream = {.buf = (const uint8_t*)cstr_str(input), .len = (size_t)cstr_size(input), .pos = 0};
  qmpc_mmkv_reader_source_t src = {.ctx_ = &stream, .read_ = mem_read, .eof_ = mem_eof};
  file_writer_t writer = {.fp = fp};

  bool ok = false;
  c_with(mmkv_reader_adapter_t adapter = {}, mmkv_reader_adapter_drop(&adapter)) {
    ok = mmkv_reader_adapter_init(&adapter, MMKV_READER_ADAPTER_TYPE_PLAINTEXT, &src, &writer, filter);
    if (ok) {
      ok = mmkv_reader_adapter_pipe(&adapter);
    }
  }

  if (ok) {
    if (fflush(fp) != 0 || fseek(fp, 0, SEEK_END) != 0) {
      ok = false;
    } else {
      long sz = ftell(fp);
      if (sz < 0 || fseek(fp, 0, SEEK_SET) != 0) {
        ok = false;
      } else if (sz > 0) {
        char* buf = cstr_resize(output, (isize_t)sz, '\0');
        if (buf == NULL || fread(buf, 1, (size_t)sz, fp) != (size_t)sz) {
          ok = false;
        }
      }
    }
  }

  fclose(fp);
  remove(kTempPath);
  CHECK(ok);
  return 0;
}

static int test_plaintext_trim(void) {
  c_with(cstr input = cstr_init(), cstr_drop(&input)) {
    // Leading u64 header (unused in plaintext pipe)
    append_varint(&input, 0);

    // 1. Leading & trailing whitespace stripped, internal spaces/tabs preserved
    append_mmkv_entry(&input, "  my key  ", "\t hello   world \r\n");
    // 2. Leading-only and trailing-only whitespace
    append_mmkv_entry(&input, "  lead key", "trail val   \t");
    // 3. No surrounding whitespace
    append_mmkv_entry(&input, "plain key", "plain   value");
    // 4. Whitespace-only and empty strings
    append_mmkv_entry(&input, "   \t\r\n ", "");
    append_mmkv_entry(&input, "absent_val", NULL);
    // 5. Long string (> 32 bytes, heap-allocated cstr) with leading/internal/trailing spaces
    append_mmkv_entry(&input, "   long   key   with   many   internal   spaces   exceeding   sso   ",
                      "  long   value   with   many   internal   spaces   and   tabs\there  \n ");
    // 6. Multi-byte UTF-8 string with internal spaces and surrounding whitespace
    append_mmkv_entry(&input, "  \xE4\xB8\xAD\xE6\x96\x87 key  ",
                      " \t\xE4\xBD\xA0\xE5\xA5\xBD   \xE4\xB8\x96\xE7\x95\x8C \r");
    // 7. Prefix-similar key to ensure filter matches exact trimmed csview
    append_mmkv_entry(&input, "  my key extra  ", "  val  ");

    c_with(cstr output = cstr_init(), cstr_drop(&output)) {
      CHECK(run_plaintext_pipe(&input, NULL, &output) == 0);
      const char* expected =
          "my key\nhello   world\n"
          "lead key\ntrail val\n"
          "plain key\nplain   value\n"
          "\n\n"
          "absent_val\n\n"
          "long   key   with   many   internal   spaces   exceeding   sso\n"
          "long   value   with   many   internal   spaces   and   tabs\there\n"
          "\xE4\xB8\xAD\xE6\x96\x87 key\n\xE4\xBD\xA0\xE5\xA5\xBD   \xE4\xB8\x96\xE7\x95\x8C\n"
          "my key extra\nval\n";
      CHECK(strcmp(cstr_str(&output), expected) == 0);
    }

    // 8. Filter matches trimmed key containing internal spaces (not prefix-similar keys)
    c_with(cstr output = cstr_init(), cstr_drop(&output)) {
      CHECK(run_plaintext_pipe(&input, "my key", &output) == 0);
      CHECK(strcmp(cstr_str(&output), "my key\nhello   world\n") == 0);
    }
  }

  puts("MMKV reader adapter plaintext unit tests passed.");
  return 0;
}

int main(void) { return test_plaintext_trim(); }
