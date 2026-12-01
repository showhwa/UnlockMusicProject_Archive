#include "hwid/hdd/ide.h"
#include "hwid_win/hdd/hdd_types.h"

QMPC_API bool qmpc_hwid_hdd_id_2_read_ide_via_scsi(qmpc_hwid_hdd_id_t* self, QMPC_DEVICE device,
                                                   [[maybe_unused]] const int drive_id) {
  bool ok = false;
  qmpc_ioctl_dword_t dummy = 0;
  for (int drive = 0; drive < 2; drive++) {
    qmpc_hdd_ide_scsi_data_t buff = {
        .hdr =
            {
                .Signature = {'S', 'C', 'S', 'I', 'D', 'I', 'S', 'K'},
                .HeaderLength = sizeof(qmpc_hdd_srb_io_control_t),
                .Timeout = 10000,
                .Length = sizeof(qmpc_hdd_scsi_payload_t),
                .ControlCode = QMPC_IOCTL_SCSI_MINIPORT_IDENTIFY,
            },
        .params = {.in = {.bDriveNumber = drive, .irDriveRegs.bCommandReg = QMPC_IDE_ATA_IDENTIFY}},
    };

    if (!self->ioctl_(device, QMPC_IOCTL_SCSI_MINIPORT, &buff, 60, &buff, sizeof(buff), &dummy, nullptr)) continue;
    if (buff.params.out.buffer.sModelNumber[0] == 0) continue;

    const char* buffer = (const char*)&buff.params.out.buffer;
    qmpc_hwid_hdd_id_from_ide_buffer(self, buffer);

    ok = true;
    // DO NOT EXIT EARLY: The same logic used in qmpc code to honor the later drives.
  }  // iter drive
  return ok;
}
