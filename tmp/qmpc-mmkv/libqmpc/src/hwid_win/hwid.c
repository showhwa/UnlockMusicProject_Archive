#include <libqmpc/hwid.h>
#include <libqmpc/hwid/hdd.h>
#include <libqmpc/log.h>
#include <libqmpc/utils/common.h>
#include <libqmpc/utils/hex.h>

#include "hwid_win/internal.h"
#include "hwid_win/net/internal.h"

#include <md5.h>
#include <stdint.h>
#include <stc/cstr.h>

typedef bool (*qmpc_hwid_hdd_id_read_func_t)(qmpc_hwid_hdd_id_t* self, QMPC_DEVICE device, const int drive_id);

typedef struct {
  qmpc_hwid_hdd_id_read_func_t read_func;
  char template[MAX_DEVICE_PATH_LEN];
  DWORD desired_access;
  DWORD share_mode;
} device_desc_t;

static const device_desc_t device_descs[] = {
    {qmpc_hwid_hdd_id_1_read_with_admin, "\\\\.\\PhysicalDrive%d", GENERIC_WRITE | GENERIC_READ,
     FILE_SHARE_READ | FILE_SHARE_WRITE},
    {qmpc_hwid_hdd_id_2_read_ide_via_scsi, "\\\\.\\Scsi%d", GENERIC_WRITE | GENERIC_READ,
     FILE_SHARE_READ | FILE_SHARE_WRITE},
    {qmpc_hwid_hdd_id_3_read_without_admin, "\\\\.\\PhysicalDrive%d", 0, FILE_SHARE_READ | FILE_SHARE_WRITE},
    {qmpc_hwid_hdd_id_4_read_ide_via_smart, "\\\\.\\PhysicalDrive%d", GENERIC_WRITE | GENERIC_READ,
     FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE},
};

cstr qmpc_hwid_disk(void) {
  char device_path[MAX_DEVICE_PATH_LEN] = {0};

  qmpc_hwid_hdd_id_t hdd_id = {0};
  qmpc_hwid_hdd_id_init(&hdd_id);
  hdd_id.ioctl_ = DeviceIoControl;

  for (const device_desc_t* desc = device_descs; desc < &device_descs[c_countof(device_descs)]; desc++) {
    for (int i = 0; i < 16; i++) {
      snprintf(device_path, sizeof(device_path), desc->template, i);
      HANDLE handle =
          CreateFileA(device_path, desc->desired_access, desc->share_mode, nullptr, OPEN_EXISTING, 0, nullptr);
      if (handle == INVALID_HANDLE_VALUE) {
        continue;
      }
      bool ok = desc->read_func(&hdd_id, handle, i);
      CloseHandle(handle);
      if (ok) {
        cstr hwid = cstr_from_fmt("%s%s%s", cstr_data(&hdd_id.s1_serial), cstr_data(&hdd_id.s2_model),
                                  cstr_data(&hdd_id.s3_revision));
        qmpc_log_verbose("Using HDD ID (method=%d): %s", (int)(desc - device_descs), cstr_data(&hwid));
        qmpc_hwid_hdd_id_deinit(&hdd_id);
        return hwid;
      }
      qmpc_hwid_hdd_id_reset(&hdd_id);
    }
  }
  qmpc_hwid_hdd_id_deinit(&hdd_id);
  qmpc_log_warning("No valid HDD id found.");
  return cstr_init();
}

cstr qmpc_hwid_network(void) {
  cstr out = cstr_init();
  if (qmpc_hwid_net_ethernet(&out) && !cstr_is_empty(&out)) {
    qmpc_log_verbose("Using Ethernet ID: %s", cstr_data(&out));
    return out;
  }
  if (qmpc_hwid_net_netbios(&out) && !cstr_is_empty(&out)) {
    qmpc_log_verbose("Using NetBIOS ID: %s", cstr_data(&out));
    return out;
  }
  cstr_clear(&out);
  qmpc_log_warning("No valid network id found.");
  return out;
}

#pragma pack(push, 1)
typedef struct {
  uint32_t data1;
  uint16_t data2;
  uint16_t data3;
  uint8_t data4[8];
} qmpc_hwid_digest_t;
#pragma pack(pop)

cstr qmpc_hwid_system_id(void) {
  MD5Context ctx_md5 = {};

  md5Init(&ctx_md5);
  c_with(auto net_id = qmpc_hwid_network(), !cstr_is_empty(&net_id), cstr_drop(&net_id))
      md5Update(&ctx_md5, cstr_data(&net_id), cstr_size(&net_id));
  c_with(auto hdd_id = qmpc_hwid_disk(), !cstr_is_empty(&hdd_id), cstr_drop(&hdd_id))
      md5Update(&ctx_md5, cstr_data(&hdd_id), cstr_size(&hdd_id));
  md5Update(&ctx_md5, "\x5C\xBD\x98\x7C\x1C\x38\x17\x8E", 8);
  md5Finalize(&ctx_md5);

  // Byteswaps (UUID-style layout of the MD5 digest)
  qmpc_hwid_digest_t* digest = (qmpc_hwid_digest_t*)ctx_md5.digest;
  digest->data1 = qmpc_htobe32(digest->data1);
  digest->data2 = qmpc_htobe16(digest->data2);
  digest->data3 = qmpc_htobe16(digest->data3);

  cstr hwid_hex = cstr_init();
  qmpc_hex_from_data_upper(&hwid_hex, ctx_md5.digest, sizeof(ctx_md5.digest));
  return hwid_hex;
}
