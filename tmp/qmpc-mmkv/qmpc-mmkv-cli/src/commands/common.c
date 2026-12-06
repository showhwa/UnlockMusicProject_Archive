#include "common.h"

#include <libqmpc/log.h>
#include <libqmpc/mmkv/dynamic.h>

#include <stc/algorithm.h>

int qmpc_mmkv_dump(const char* output, csview path, csview key, const char* filter,
                   mmkv_reader_adapter_type_t adapter_type) {
  int rc = 0;

  const char* output_label = output ? output : "-";
  qmpc_log_verbose("Opening output file: %s", output_label);
  c_with(file_writer_t w = {}, file_writer_drop(&w)) {
    if (!file_writer_init_from_path(&w, output)) {
      rc = 1;
      qmpc_log_error("Failed to open output file: %s", output_label);
      continue;
    }

    qmpc_log_verbose("Initializing mmkv file/cipher reader...");
    c_with(qmpc_mmkv_reader_dynamic_t r = {0}, qmpc_mmkv_reader_dynamic_drop(&r)) {
      if (!qmpc_mmkv_reader_dynamic_init_from_file(&r, path, key)) {
        rc = 2;
        qmpc_log_error("Failed to initialize mmkv file/cipher reader");
        continue;
      }

      qmpc_mmkv_reader_source_t mmkv_source = {
          .ctx_ = &r,
          .expected_size_ = (uint32_t)qmpc_mmkv_reader_dynamic_size(&r),
          .read_ = (qmpc_mmkv_reader_fn_read_t)qmpc_mmkv_reader_dynamic_read,
          .eof_ = (qmpc_mmkv_reader_fn_eof_t)qmpc_mmkv_reader_dynamic_eof,
      };

      c_with(mmkv_reader_adapter_t adapter = {}, mmkv_reader_adapter_drop(&adapter)) {
        qmpc_log_verbose("Initializing mmkv reader adapter...");
        if (!mmkv_reader_adapter_init(&adapter, adapter_type, &mmkv_source, &w, filter)) {
          rc = 3;
          qmpc_log_error("Failed to initialize mmkv reader adapter");
          continue;
        }
        qmpc_log_verbose("Decrypting mmkv to output...");
        if (!mmkv_reader_adapter_pipe(&adapter)) {
          rc = 4;
          qmpc_log_error("Failed to pipe mmkv to output.");
          continue;
        }
      }

      if (rc == 0) {
        // CRC is only available for cipher mode (yet).
        if (r.type_ == QMPC_MMKV_DYNAMIC_TYPE_CIPHER) {
          if (!qmpc_mmkv_cipher_reader_crc_valid(&r.data_.cipher_)) {
            qmpc_log_error("Dump error: CRC mismatch (expected: 0x%08x, actual: 0x%08x)", r.data_.cipher_.crc32_,
                           r.data_.cipher_.crc32_rolling_);
            rc = 5;
          }
        }
      }  // if (rc == 0)
    }  // qmpc_mmkv_cipher_reader_t r

    if (rc != 0) file_writer_unlink(&w);
  }  // file_writer_t w

  return rc;
}
