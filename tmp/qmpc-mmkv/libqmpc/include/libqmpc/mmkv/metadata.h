#pragma once

#include <stdint.h>
#include <stc/csview.h>

#include <libqmpc/export.h>

#pragma pack(push, 1)
typedef struct {
  // CRC32 of the encrypted payload
  uint32_t crc32;
  uint32_t _unused_1;
  uint32_t _unused_2;
  uint8_t iv[16];  // aes-cfb-128 iv
  uint32_t real_size;
  uint32_t _unused_3;
  uint32_t _unused_4;
} qmpc_mmkv_crc_hdr_t;
#pragma pack(pop)

QMPC_API bool qmpc_mmkv_load_metadata(qmpc_mmkv_crc_hdr_t* hdr, csview file_path);
