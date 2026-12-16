#include "mmkv_reader_adapter.h"
#include <libqmpc/log.h>
#include <libqmpc/mmkv/reader.h>
#include <libqmpc/utils/common.h>
#include <libqmpc/utils/str.h>

#include <ctype.h>
#include <limits.h>
#include <string.h>

#include <stc/common.h>
#include <stc/cstr.h>
#include <stc/csview.h>

bool mmkv_reader_adapter_pipe__raw(mmkv_reader_adapter_t* self) {
  auto r = self->r_;
  if (r->expected_size_ < 4) {
    qmpc_log_error("Expected mmkv size is too small");
    return false;
  }

  // Write the "content size"
  uint32_t expected_size_le = qmpc_htole32(r->expected_size_ - 4);
  if (fwrite(&expected_size_le, 1, sizeof(expected_size_le), self->w_->fp) != sizeof(expected_size_le)) {
    qmpc_log_error("Failed to write expected mmkv size to output file");
    return false;
  }

  while (!r->eof_(r->ctx_)) {
    uint8_t buffer[4096];
    size_t read_len = r->read_(r->ctx_, buffer, sizeof(buffer));
    if (read_len == 0) break;
    size_t write_len = fwrite(buffer, 1, read_len, self->w_->fp);
    if (write_len != read_len) {
      qmpc_log_error("Failed to write mmkv data to output file");
      return false;
    }
  }
  return true;
}

static inline csview trim_whitespace_cstr(const cstr* str) {
  // Trim leading and trailing whitespace from the string
  const char* buf = cstr_str(str);
  isize_t start = 0;
  isize_t end = cstr_size(str);

  while (start < end && isspace((unsigned char)buf[start])) {
    start++;
  }
  while (end > start && isspace((unsigned char)buf[end - 1])) {
    end--;
  }

  return csview_from_n(buf + start, end - start);
}

bool mmkv_reader_adapter_pipe__plaintext(mmkv_reader_adapter_t* self) {
  bool ok = false;
  csview filter_sv = self->filter_ ? csview_from(self->filter_) : csview_init();
  cstr key = cstr_with_capacity(32);
  cstr value = cstr_with_capacity(256);
  c_defer(cstr_drop(&key), cstr_drop(&value)) {
    uint64_t _unused;
    if (!qmpc_mmkv_reader__read_u64(&self->mmkv_reader_, &_unused, -1, NULL)) continue;

    ok = true;
    while (!qmpc_mmkv_reader_eof(&self->mmkv_reader_)) {
      if (!qmpc_mmkv_reader_read_string(&self->mmkv_reader_, &key, -1, NULL) ||
          !qmpc_mmkv_reader_read_optional_string(&self->mmkv_reader_, &value)) {
        ok = false;
        break;
      }

      // Trim leading and trailing whitespace from key and value
      csview key_sv = trim_whitespace_cstr(&key);
      csview value_sv = trim_whitespace_cstr(&value);

      if (self->filter_ && !qmpc_str_eq_sv(key_sv, filter_sv)) continue;

      if (key_sv.size > INT_MAX || value_sv.size > INT_MAX) {
        ok = false;
        break;
      }

      if (fprintf(self->w_->fp, "%.*s\n%.*s\n", (int)key_sv.size, key_sv.buf, (int)value_sv.size, value_sv.buf) <= 0) {
        ok = false;
        break;
      }
    }
  }
  return ok;
}

void mmkv_reader_adapter_drop(mmkv_reader_adapter_t* self) {
  switch (self->type_) {
    case MMKV_READER_ADAPTER_TYPE_RAW:
      break;
    case MMKV_READER_ADAPTER_TYPE_PLAINTEXT:
      qmpc_mmkv_reader_drop(&self->mmkv_reader_);
      break;
    default:
      break;
  }
  memset(self, 0, sizeof(*self));
}
