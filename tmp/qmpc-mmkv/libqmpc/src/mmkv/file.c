#include "libqmpc/mmkv/file.h"
#include "libqmpc/log.h"
#include "libqmpc/mmkv/metadata.h"
#include "libqmpc/utils/common.h"

#include <string.h>

QMPC_API bool qmpc_mmkv_file_reader_init_from_path(qmpc_mmkv_file_reader_t* self, csview file_path) {
  memset(self, 0, sizeof(*self));
  if (!file_path.buf || file_path.size == 0) return false;

  size_t hdr_size = 0;
  bool has_hdr_size = false;
  qmpc_mmkv_crc_hdr_t hdr;
  if (qmpc_mmkv_load_metadata(&hdr, file_path)) {
    if (hdr.real_size <= UINT32_MAX - sizeof(uint32_t)) {
      hdr_size = (size_t)hdr.real_size + sizeof(uint32_t);
      has_hdr_size = true;
    } else {
      qmpc_log_warning("qmpc_mmkv_file_reader_init_from_path: invalid metadata real_size (0x%08x)", hdr.real_size);
    }
  } else {
    qmpc_log_warning("qmpc_mmkv_file_reader_init_from_path: init metadata failed (file=%.*s)", (int)file_path.size,
                     file_path.buf);
  }

  bool ok = false;
  if (qmpc_mmap_init_sv(&self->map_, file_path)) {
    if (!has_hdr_size && self->map_.size >= sizeof(uint32_t)) {
      uint32_t raw_len = 0;
      memcpy(&raw_len, self->map_.data, sizeof(raw_len));
      uint32_t content_len = qmpc_letoh32(raw_len);
      if (content_len <= UINT32_MAX - sizeof(uint32_t)) {
        hdr_size = (size_t)content_len + sizeof(uint32_t);
      } else {
        qmpc_log_warning("qmpc_mmkv_file_reader_init_from_path: invalid header length (0x%08x)", content_len);
      }
    }
    self->mmkv_len_ = QMPC_MIN(hdr_size, self->map_.size);
    self->mmkv_view_ = self->map_.data;
    ok = true;
  } else {
    qmpc_log_error("qmpc_mmkv_file_reader: init mmap failed (file=%.*s)", (int)file_path.size, file_path.buf);
    qmpc_mmkv_file_reader_drop(self);
  }

  return ok;
}

QMPC_API void qmpc_mmkv_file_reader_drop(qmpc_mmkv_file_reader_t* self) {
  if (self == NULL) return;
  qmpc_mmap_drop(&self->map_);
  memset(self, 0, sizeof(*self));
}

QMPC_API size_t qmpc_mmkv_file_reader_read(qmpc_mmkv_file_reader_t* self, uint8_t* buffer, size_t len) {
  if (self->mmkv_view_ == NULL || buffer == NULL || len == 0) return 0;

  if (self->offset_ >= self->mmkv_len_) return 0;  // avoid size_t underflow on truncated files
  len = QMPC_MIN(len, self->mmkv_len_ - self->offset_);
  memcpy(buffer, self->mmkv_view_ + self->offset_, len);
  self->offset_ += len;
  return len;
}
