#pragma once

#include "libqmpc/export.h"
#include "libqmpc/utils/mmap.h"

#include <stdint.h>
#include <stdio.h>
#include <stc/csview.h>

typedef struct {
  qmpc_mmap_t map_;
  const uint8_t* mmkv_view_;
  uint32_t crc32_;
  size_t mmkv_len_;

  size_t offset_;
} qmpc_mmkv_file_reader_t;

QMPC_API bool qmpc_mmkv_file_reader_init_from_path(qmpc_mmkv_file_reader_t* self, csview file_path);
QMPC_API void qmpc_mmkv_file_reader_drop(qmpc_mmkv_file_reader_t* self);
QMPC_API size_t qmpc_mmkv_file_reader_read(qmpc_mmkv_file_reader_t* self, uint8_t* buffer, size_t len);
static inline bool qmpc_mmkv_file_reader_eof(qmpc_mmkv_file_reader_t* self) {
  return self->offset_ >= self->mmkv_len_;
}
