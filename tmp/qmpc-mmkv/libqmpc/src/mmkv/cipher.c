#include "libqmpc/mmkv/cipher.h"
#include "libqmpc/crypto/aes_cfb_128.h"
#include "libqmpc/crypto/crc32.h"
#include "libqmpc/log.h"
#include "libqmpc/utils/common.h"
#include "libqmpc/mmkv/metadata.h"
#include "libqmpc/utils/mmap.h"

#include <string.h>

bool qmpc_mmkv_cipher_reader_init_from_path(qmpc_mmkv_cipher_reader_t* self, csview file_path, csview key) {
  memset(self, 0, sizeof(*self));

  if (!key.buf || key.size != 16) {
    qmpc_log_error("qmpc_mmkv_cipher_reader: key must be 16 bytes (got %d)", (int)key.size);
    return false;
  }
  if (!file_path.buf || file_path.size == 0) {
    qmpc_log_error("qmpc_mmkv_cipher_reader: empty file_path");
    return false;
  }

  qmpc_mmkv_crc_hdr_t hdr;
  if (!qmpc_mmkv_load_metadata(&hdr, file_path)) {
    qmpc_log_error("qmpc_mmkv_cipher_reader: init metadata failed (file=%.*s)", (int)file_path.size, file_path.buf);
    return false;
  }

  if (hdr.real_size > UINT32_MAX - sizeof(uint32_t)) {
    qmpc_log_error("qmpc_mmkv_cipher_reader: invalid mmkv real_size (0x%08x)", hdr.real_size);
    return false;
  }

  self->crc32_rolling_ = 0;
  self->crc32_ = hdr.crc32;
  self->offset_ = sizeof(uint32_t);
  self->mmkv_len_ = (size_t)hdr.real_size + sizeof(uint32_t);
  qmpc_aes_128_cfb_init(&self->aes_, (const uint8_t*)key.buf, hdr.iv);

  if (!qmpc_mmap_init_sv(&self->map_, file_path)) {
    qmpc_mmkv_cipher_reader_drop(self);
    qmpc_log_error("qmpc_mmkv_cipher_reader: init mmap failed (file=%.*s)", (int)file_path.size, file_path.buf);
    return false;
  }
  self->mmkv_view_ = self->map_.data;
  self->mmkv_len_ = QMPC_MIN(self->mmkv_len_, self->map_.size);
  return true;
}

void qmpc_mmkv_cipher_reader_drop(qmpc_mmkv_cipher_reader_t* self) {
  if (self == NULL) return;
  qmpc_mmap_drop(&self->map_);
  qmpc_aes_128_cfb_drop(&self->aes_);
  memset(self, 0, sizeof(*self));
}

size_t qmpc_mmkv_cipher_reader_read(qmpc_mmkv_cipher_reader_t* self, uint8_t* buffer, size_t len) {
  if (self->mmkv_view_ == NULL || buffer == NULL || len == 0) return 0;

  if (self->offset_ >= self->mmkv_len_) return 0;  // avoid size_t underflow on truncated files
  len = QMPC_MIN(len, self->mmkv_len_ - self->offset_);
  memcpy(buffer, self->mmkv_view_ + self->offset_, len);
  self->offset_ += len;
  self->crc32_rolling_ = qmpc_hash_crc32(buffer, len, self->crc32_rolling_);
  qmpc_aes_128_cfb_decrypt(&self->aes_, buffer, len);
  return len;
}
