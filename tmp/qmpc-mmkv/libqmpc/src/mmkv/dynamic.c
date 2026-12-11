#include <libqmpc/mmkv/dynamic.h>
#include <libqmpc/mmkv/cipher.h>

QMPC_API bool qmpc_mmkv_reader_dynamic_init_from_file(qmpc_mmkv_reader_dynamic_t* self, csview file_path, csview key) {
  memset(self, 0, sizeof(*self));
  if (key.buf && key.size == 16) {
    if (!qmpc_mmkv_cipher_reader_init_from_path(&self->data_.cipher_, file_path, key)) return false;
    self->vtb_.drop = (void (*)(void*))qmpc_mmkv_cipher_reader_drop;
    self->vtb_.read = (size_t (*)(void*, uint8_t*, size_t))qmpc_mmkv_cipher_reader_read;
    self->vtb_.eof = (bool (*)(void*))qmpc_mmkv_cipher_reader_eof;
    self->type_ = QMPC_MMKV_DYNAMIC_TYPE_CIPHER;
  } else {
    if (!qmpc_mmkv_file_reader_init_from_path(&self->data_.file_, file_path)) return false;
    self->vtb_.drop = (void (*)(void*))qmpc_mmkv_file_reader_drop;
    self->vtb_.read = (size_t (*)(void*, uint8_t*, size_t))qmpc_mmkv_file_reader_read;
    self->vtb_.eof = (bool (*)(void*))qmpc_mmkv_file_reader_eof;
    self->type_ = QMPC_MMKV_DYNAMIC_TYPE_FILE;
  }
  return true;
}
