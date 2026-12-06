#include "hwid/hdd/ide.h"
#include "hwid_win/hdd/hdd_types.h"

QMPC_API bool qmpc_hwid_hdd_id_4_read_ide_via_smart(qmpc_hwid_hdd_id_t* self, QMPC_DEVICE device,
                                                    [[maybe_unused]] const int drive_id) {
  qmpc_ioctl_dword_t dummy = 0;
  qmpc_hdd_get_version_in_params_t dummy2 = {};
  if (!self->ioctl_(device, QMPC_IOCTL_SMART_GET_VERSION, nullptr, 0, &dummy2, sizeof(dummy2), &dummy, nullptr))
    return false;

  qmpc_hdd_smart_params_io_t buff = {.in = {.irDriveRegs = {.bCommandReg = QMPC_IDE_ATA_IDENTIFY}}};
  if (!self->ioctl_(device, QMPC_IOCTL_SMART_RCV_DRIVE_DATA, &buff, sizeof(buff.in), &buff, sizeof(buff), &dummy,
                    nullptr))
    return false;

  if (buff.out_identify.cBufferSize <= 0x2e) return false;
  const char* buffer = (const char*)buff.out_identify.bBuffer;
  qmpc_hwid_hdd_id_from_ide_buffer(self, buffer);
  return true;
}
