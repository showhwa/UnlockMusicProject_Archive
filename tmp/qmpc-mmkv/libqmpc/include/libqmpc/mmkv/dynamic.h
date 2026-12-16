#pragma once

#include "file.h"
#include "cipher.h"

#include <string.h>

typedef struct {
  void (*drop)(void*);
  size_t (*read)(void*, uint8_t*, size_t);
  bool (*eof)(void*);
} qmpc_mmkv_reader_dynamic_vtb_t;

#define QMPC_MMKV_DYNAMIC_TYPE_FILE (1)
#define QMPC_MMKV_DYNAMIC_TYPE_CIPHER (2)

typedef struct {
  union {
    qmpc_mmkv_cipher_reader_t cipher_;
    qmpc_mmkv_file_reader_t file_;
  } data_;
  qmpc_mmkv_reader_dynamic_vtb_t vtb_;
  uint32_t type_;
} qmpc_mmkv_reader_dynamic_t;

QMPC_API bool qmpc_mmkv_reader_dynamic_init_from_file(qmpc_mmkv_reader_dynamic_t* self, csview file_path, csview key);
static inline void qmpc_mmkv_reader_dynamic_drop(qmpc_mmkv_reader_dynamic_t* self) {
  if (!self) return;
  if (self->vtb_.drop) {
    self->vtb_.drop(&self->data_);
  }
  memset(self, 0, sizeof(*self));
}
static inline size_t qmpc_mmkv_reader_dynamic_read(qmpc_mmkv_reader_dynamic_t* self, uint8_t* buffer, size_t len) {
  return self->vtb_.read ? self->vtb_.read(&self->data_, buffer, len) : 0;
}
static inline bool qmpc_mmkv_reader_dynamic_eof(qmpc_mmkv_reader_dynamic_t* self) {
  return !self->vtb_.eof || self->vtb_.eof(&self->data_);
}
static inline size_t qmpc_mmkv_reader_dynamic_size(qmpc_mmkv_reader_dynamic_t* self) {
  switch (self->type_) {
    case QMPC_MMKV_DYNAMIC_TYPE_CIPHER:
      return self->data_.cipher_.mmkv_len_;
    case QMPC_MMKV_DYNAMIC_TYPE_FILE:
      return self->data_.file_.mmkv_len_;
    default:
      return 0;
  }
}
