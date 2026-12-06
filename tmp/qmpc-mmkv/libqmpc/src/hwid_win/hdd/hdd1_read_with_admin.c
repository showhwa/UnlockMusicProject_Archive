// see: ReadPhysicalDriveInNTWithAdminRights

#include "hwid/hdd/ide.h"
#include "hwid_win/hdd/hdd_types.h"

static bool is_atapi_device(const uint32_t device_map, const int drive_id) {
  if (drive_id < 0 || drive_id >= 28) return false;
  return (device_map & (1u << (unsigned)(drive_id + 4))) != 0;
}

QMPC_API bool qmpc_hwid_hdd_id_1_read_with_admin(qmpc_hwid_hdd_id_t* self, QMPC_DEVICE device, const int drive_id) {
  qmpc_hdd_get_version_in_params_t params = {};
  qmpc_ioctl_dword_t dummy = 0;
  if (!self->ioctl_(device, QMPC_IOCTL_SMART_GET_VERSION, nullptr, 0, &params, sizeof(params), &dummy, nullptr)) {
    return false;
  }
  if (params.bIDEDeviceMap == 0) return false;

  const bool is_atapi = is_atapi_device(params.bIDEDeviceMap, drive_id);
  qmpc_hdd_send_cmd_in_params_t scip = {
      .cBufferSize = QMPC_HDD_IDENTIFY_BUFFER_SIZE,
      .irDriveRegs =
          {
              .bFeaturesReg = 0,
              .bSectorCountReg = 1,
              .bCylLowReg = 0,
              .bCylHighReg = 0,
              .bDriveHeadReg = 0xA0 | ((drive_id & 1) << 4),
              .bCommandReg = is_atapi ? QMPC_IDE_ATAPI_IDENTIFY : QMPC_IDE_ATA_IDENTIFY,
          },
      .bDriveNumber = (uint8_t)drive_id,
  };
  qmpc_hdd_send_cmd_out_identify_t scop = {};
  if (!self->ioctl_(device, QMPC_IOCTL_SMART_RCV_DRIVE_DATA, &scip, 0x20, &scop, sizeof(scop), &dummy, nullptr))
    return false;

  if (scop.cBufferSize <= 46) return false;
  const char* buffer = (const char*)scop.bBuffer;
  qmpc_hwid_hdd_id_from_ide_buffer(self, buffer);
  return true;
}
