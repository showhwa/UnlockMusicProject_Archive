// see: ReadPhysicalDriveInNTWithZeroRights

#include "hwid/hdd/hdd_helper.h"
#include "hwid_win/hdd/hdd_types.h"
#include <libqmpc/hwid/hdd.h>
#include <libqmpc/log.h>

#include <ctype.h>
#include <string.h>

/**
 * Check if the serial number is valid.
 * @param serial The serial number to check.
 */
static bool is_valid_serial(const char* serial) {
  return isalnum((unsigned char)serial[0]) || isalnum((unsigned char)serial[19]);
}

#define MSG_DIFFER_WITH_QMPC "result will be different with qmpc"

static bool safe_decode(cstr* out, const char* buffer, uint32_t off, bool flip, bool is_serial) {
  char decoded[QMPC_HDD_DRIVE_INFO_DATA_SIZE] = {0};
  qmpc_flipAndCodeBytes(buffer, off, flip, decoded);
  for (size_t i = 0x100; i < sizeof(decoded); i++) {
    if (decoded[i] != '\0') {
      qmpc_log_warning(
          "%s:%s: "
          "decoded string length is too long: %u, " MSG_DIFFER_WITH_QMPC,
          __FILE_NAME__, __func__, (unsigned int)strlen(decoded));
      return false;
    }
  }
  if (is_serial && !is_valid_serial(decoded)) {
    qmpc_log_verbose("serial invalid: %s", decoded);
    return false;
  }
  cstr_assign(out, decoded);
  return true;
}

QMPC_API bool qmpc_hwid_hdd_id_3_read_without_admin(qmpc_hwid_hdd_id_t* self, QMPC_DEVICE device,
                                                    [[maybe_unused]] const int drive_id) {
  qmpc_ioctl_dword_t dummy = 0;
  qmpc_hdd_storage_property_query_t query = {
      .PropertyId = QMPC_STORAGE_DEVICE_PROPERTY,
      .QueryType = QMPC_PROPERTY_STANDARD_QUERY,
  };
  qmpc_hdd_drive_info_data_t props = {};
  const uint32_t ioctl = QMPC_IOCTL_STORAGE_QUERY_PROPERTY;
  if (!self->ioctl_(device, ioctl, &query, sizeof(query), &props, QMPC_HDD_DRIVE_INFO_DATA_SIZE, &dummy, nullptr))
    return false;

  // Sanity check: do not let it read past the end of the buffer.
  uint32_t off_serial = props.hdr.SerialNumberOffset;
  uint32_t off_model = props.hdr.ProductIdOffset;
  uint32_t off_revision = props.hdr.ProductRevisionOffset;
  if (off_serial >= QMPC_HDD_DRIVE_INFO_DATA_SIZE || off_model >= QMPC_HDD_DRIVE_INFO_DATA_SIZE ||
      off_revision >= QMPC_HDD_DRIVE_INFO_DATA_SIZE) {
    qmpc_log_warning(
        "%s:%s: "
        "offset out of bounds (" MSG_DIFFER_WITH_QMPC
        "): "
        "serial=%u, model=%u, revision=%u",
        __FILE_NAME__, __func__, off_serial, off_model, off_revision);
    return false;
  }

  const char* buffer = (const char*)&props;
  bool ok = safe_decode(&self->s1_serial, buffer, off_serial, true, true) &&
            safe_decode(&self->s2_model, buffer, off_model, false, false) &&
            safe_decode(&self->s3_revision, buffer, off_revision, false, false);
  if (!ok) {
    qmpc_hwid_hdd_id_reset(self);
    return false;
  }

  return true;
}
