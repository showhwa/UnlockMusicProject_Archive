#pragma once

#include <stc/cstr.h>
#include <libqmpc/darwin/udid.h>
#include <libqmpc/export.h>

typedef struct {
  cstr home_dir;
  cstr home_sandbox_dir;
  cstr mmkv_dir;
} qmpc_darwin_mmkv_discovery_t;

typedef qmpc_udid_enum_callback_t qmpc_darwin_mmkv_discovery_enum_udid_callback_t;

QMPC_API bool qmpc_darwin_mmkv_discovery_init(qmpc_darwin_mmkv_discovery_t* self, csview home_dir);
QMPC_API bool qmpc_darwin_mmkv_discovery_default(qmpc_darwin_mmkv_discovery_t* self);
QMPC_API void qmpc_darwin_mmkv_discovery_drop(qmpc_darwin_mmkv_discovery_t* self);
QMPC_API int qmpc_darwin_mmkv_discovery_enum_udid(qmpc_darwin_mmkv_discovery_t* self,
                                                  qmpc_darwin_mmkv_discovery_enum_udid_callback_t* callback, void* ctx);
QMPC_API bool qmpc_darwin_mmkv_discovery_udid_to_mmkv(qmpc_darwin_mmkv_discovery_t* self, cstr* mmkv_path,
                                                      cstr* mmkv_key, csview udid);
