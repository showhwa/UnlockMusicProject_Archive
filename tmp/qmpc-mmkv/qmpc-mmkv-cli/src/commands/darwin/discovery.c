#include "discovery.h"

#include <libqmpc/log.h>
#include <libqmpc/utils/fs.h>
#include <libqmpc/utils/mmap.h>
#include <stc/cstr.h>

#include <libqmpc/darwin/udid.h>
#include <stc/types.h>
#include <string.h>

#define FMT_QUOTED_TEXT "\"%s\""

bool qmpc_darwin_mmkv_discovery_init(qmpc_darwin_mmkv_discovery_t* self, csview home_dir) {
  memset(self, 0, sizeof(*self));
  self->home_dir = cstr_from_sv(home_dir);
  self->home_sandbox_dir = qmpc_path_join_2(home_dir, "Library/Containers/com.tencent.QQMusicMac/Data");
  self->mmkv_dir = qmpc_path_join_2(cstr_sv(&self->home_sandbox_dir), "Library/Application Support/QQMusicMac/iData");
  return true;
}

bool qmpc_darwin_mmkv_discovery_default(qmpc_darwin_mmkv_discovery_t* self) {
  cstr home_dir = cstr_init();
  if (!qmpc_path_get_home_dir(&home_dir)) {
    cstr_drop(&home_dir);
    return false;
  }
  bool result = qmpc_darwin_mmkv_discovery_init(self, cstr_sv(&home_dir));
  cstr_drop(&home_dir);
  return result;
}

void qmpc_darwin_mmkv_discovery_drop(qmpc_darwin_mmkv_discovery_t* self) {
  cstr_drop(&self->mmkv_dir);
  cstr_drop(&self->home_sandbox_dir);
  cstr_drop(&self->home_dir);
}

typedef struct {
  qmpc_darwin_mmkv_discovery_t* inst;
  void* callback;
  void* ctx;
  int count;
} qmpc_darwin_mmkv_proxy_data_t;

static void qmpc_darwin_mmkv_udid_callback_proxy(void* data, csview udid) {
  auto self = (qmpc_darwin_mmkv_proxy_data_t*)data;
  auto callback = (qmpc_darwin_mmkv_discovery_enum_udid_callback_t*)self->callback;
  callback(self->ctx, udid);
  self->count++;
}

static int qmpc_darwin_mmkv_discovery_enum_udid_from_home(qmpc_darwin_mmkv_discovery_t* self, csview home_dir,
                                                          qmpc_darwin_mmkv_discovery_enum_udid_callback_t* callback,
                                                          void* ctx) {
  cstr plist_path = qmpc_path_join_2(home_dir, "Library/Preferences/com.tencent.QQMusicMac.plist");
  if (!qmpc_file_exists(cstr_sv(&plist_path))) {
    qmpc_log_verbose("%s: plist missing: %s", __func__, cstr_str(&plist_path));
    cstr_drop(&plist_path);
    return 0;
  }

  qmpc_mmap_t mmap = {0};
  if (!qmpc_mmap_init(&mmap, cstr_str(&plist_path))) {
    qmpc_log_error("%s: failed to open plist: %s", __func__, cstr_str(&plist_path));
    cstr_drop(&plist_path);
    return 0;
  }

  qmpc_darwin_mmkv_proxy_data_t proxy_data = {
      .inst = self,
      .callback = (void*)callback,
      .ctx = ctx,
      .count = 0,
  };

  qmpc_udid_enum_from_plist(mmap.data, mmap.size, qmpc_darwin_mmkv_udid_callback_proxy, &proxy_data);
  qmpc_mmap_drop(&mmap);
  cstr_drop(&plist_path);
  return proxy_data.count;
}

int qmpc_darwin_mmkv_discovery_enum_udid(qmpc_darwin_mmkv_discovery_t* self,
                                         qmpc_darwin_mmkv_discovery_enum_udid_callback_t* callback, void* ctx) {
  int count = 0;
  count += qmpc_darwin_mmkv_discovery_enum_udid_from_home(self, cstr_sv(&self->home_dir), callback, ctx);
  count += qmpc_darwin_mmkv_discovery_enum_udid_from_home(self, cstr_sv(&self->home_sandbox_dir), callback, ctx);
  return count;
}

bool qmpc_darwin_mmkv_discovery_udid_to_mmkv(qmpc_darwin_mmkv_discovery_t* self, cstr* mmkv_path, cstr* mmkv_key,
                                             csview udid) {
  qmpc_log_trace("%s: enter, udid=%.*s", __func__, (int)udid.size, udid.buf ? udid.buf : "");
  cstr mmkv_name = cstr_init();
  if (!qmpc_udid_to_mmkv(&mmkv_name, mmkv_key, udid, QMPC_MAC_UDID_DB_EKEY)) {
    qmpc_log_warning("%s: failed to convert udid to mmkv: %.*s", __func__, (int)udid.size, udid.buf ? udid.buf : "");
    cstr_clear(mmkv_path);
    cstr_clear(mmkv_key);
    cstr_drop(&mmkv_name);
    return false;
  }

  cstr_take(mmkv_path, qmpc_path_join_2(cstr_sv(&self->mmkv_dir), cstr_str(&mmkv_name)));
  cstr_drop(&mmkv_name);
  return true;
}
