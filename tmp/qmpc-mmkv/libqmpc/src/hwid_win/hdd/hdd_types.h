#pragma once

#include <stddef.h>
#include <stdint.h>

#define QMPC_IOCTL_SMART_GET_VERSION (0x00074080u)
#define QMPC_IOCTL_SMART_RCV_DRIVE_DATA (0x0007C088u)
#define QMPC_IOCTL_SCSI_MINIPORT (0x0004D008u)
#define QMPC_IOCTL_SCSI_MINIPORT_IDENTIFY (0x001B0501u)
#define QMPC_IOCTL_STORAGE_QUERY_PROPERTY (0x002D1400u)

#define QMPC_IDE_ATAPI_IDENTIFY (0xA1u)
#define QMPC_IDE_ATA_IDENTIFY (0xECu)

#define QMPC_HDD_IDENTIFY_BUFFER_SIZE (512u)
#define QMPC_HDD_DRIVE_INFO_DATA_SIZE (0x800u)

enum {
  QMPC_STORAGE_DEVICE_PROPERTY = 0,
  QMPC_PROPERTY_STANDARD_QUERY = 0,
};

#pragma pack(push, 1)

typedef struct {
  uint8_t bVersion;
  uint8_t bRevision;
  uint8_t bReserved;
  uint8_t bIDEDeviceMap;
  uint32_t fCapabilities;
  uint32_t dwReserved[4];
} qmpc_hdd_get_version_in_params_t;

typedef struct {
  uint8_t bFeaturesReg;
  uint8_t bSectorCountReg;
  uint8_t bSectorNumberReg;
  uint8_t bCylLowReg;
  uint8_t bCylHighReg;
  uint8_t bDriveHeadReg;
  uint8_t bCommandReg;
  uint8_t bReserved;
} qmpc_hdd_ide_regs_t;

typedef struct {
  uint32_t cBufferSize;
  qmpc_hdd_ide_regs_t irDriveRegs;
  uint8_t bDriveNumber;
  uint8_t bReserved[3];
  uint32_t dwReserved[4];
  uint8_t bBuffer[1];
} qmpc_hdd_send_cmd_in_params_t;

typedef struct {
  uint8_t bDriverError;
  uint8_t bIDEError;
  uint8_t bReserved[2];
  uint32_t dwReserved[2];
} qmpc_hdd_driver_status_t;

typedef struct {
  uint32_t cBufferSize;
  qmpc_hdd_driver_status_t DriverStatus;
  uint8_t bBuffer[1];
} qmpc_hdd_send_cmd_out_params_t;

typedef struct {
  uint32_t cBufferSize;
  qmpc_hdd_driver_status_t DriverStatus;
  uint8_t bBuffer[QMPC_HDD_IDENTIFY_BUFFER_SIZE];
} qmpc_hdd_send_cmd_out_identify_t;

typedef struct {
  uint32_t HeaderLength;
  char Signature[8];
  uint32_t Timeout;
  uint32_t ControlCode;
  uint32_t ReturnCode;
  uint32_t Length;
} qmpc_hdd_srb_io_control_t;

typedef struct {
  uint16_t wGenConfig;
  uint16_t wNumCyls;
  uint16_t wReserved;
  uint16_t wNumHeads;
  uint16_t wBytesPerTrack;
  uint16_t wBytesPerSector;
  uint16_t wSectorsPerTrack;
  uint16_t wVendorUnique[3];
  char sSerialNumber[20];
  uint16_t wBufferType;
  uint16_t wBufferSize;
  uint16_t wECCSize;
  char sFirmwareRev[8];
  char sModelNumber[40];
  uint16_t wMoreVendorUnique;
  uint16_t wDoubleWordIO;
  uint16_t wCapabilities;
  uint16_t wReserved1;
  uint16_t wPIOTiming;
  uint16_t wDMATiming;
  uint16_t wBS;
  uint16_t wNumCurrentCyls;
  uint16_t wNumCurrentHeads;
  uint16_t wNumCurrentSectorsPerTrack;
  uint32_t ulCurrentSectorCapacity;
  uint16_t wMultSectorStuff;
  uint32_t ulTotalAddressableSectors;
  uint16_t wSingleWordDMA;
  uint16_t wMultiWordDMA;
  uint8_t bReserved[128];
} qmpc_hdd_id_sector_t;

typedef struct {
  uint32_t cBufferSize;
  qmpc_hdd_driver_status_t DriverStatus;
  qmpc_hdd_id_sector_t buffer;
} qmpc_hdd_send_cmd_out_ide_t;

typedef union {
  qmpc_hdd_send_cmd_in_params_t in;
  qmpc_hdd_send_cmd_out_ide_t out;
  uint8_t _padding[0x211];
} qmpc_hdd_scsi_payload_t;

typedef struct {
  qmpc_hdd_srb_io_control_t hdr;
  qmpc_hdd_scsi_payload_t params;
} qmpc_hdd_ide_scsi_data_t;

typedef union {
  qmpc_hdd_send_cmd_in_params_t in;
  qmpc_hdd_send_cmd_out_params_t out;
  qmpc_hdd_send_cmd_out_identify_t out_identify;
  uint8_t padding[0x221];
} qmpc_hdd_smart_params_io_t;

#pragma pack(pop)

typedef struct {
  uint32_t PropertyId;
  uint32_t QueryType;
  uint8_t AdditionalParameters[1];
} qmpc_hdd_storage_property_query_t;

typedef struct {
  uint32_t Version;
  uint32_t Size;
  uint8_t DeviceType;
  uint8_t DeviceTypeModifier;
  uint8_t RemovableMedia;
  uint8_t CommandQueueing;
  uint32_t VendorIdOffset;
  uint32_t ProductIdOffset;
  uint32_t ProductRevisionOffset;
  uint32_t SerialNumberOffset;
  uint32_t BusType;
  uint32_t RawPropertiesLength;
  uint8_t RawDeviceProperties[1];
} qmpc_hdd_storage_device_descriptor_t;

typedef union {
  qmpc_hdd_storage_device_descriptor_t hdr;
  char buffer[QMPC_HDD_DRIVE_INFO_DATA_SIZE + 1];
} qmpc_hdd_drive_info_data_t;

static_assert(sizeof(qmpc_hdd_get_version_in_params_t) == 24, "GETVERSIONINPARAMS size mismatch");
static_assert(sizeof(qmpc_hdd_ide_regs_t) == 8, "IDEREGS size mismatch");
static_assert(sizeof(qmpc_hdd_send_cmd_in_params_t) == 33, "SENDCMDINPARAMS size mismatch");
static_assert(sizeof(qmpc_hdd_driver_status_t) == 12, "DRIVERSTATUS size mismatch");
static_assert(sizeof(qmpc_hdd_send_cmd_out_params_t) == 17, "SENDCMDOUTPARAMS size mismatch");
static_assert(sizeof(qmpc_hdd_send_cmd_out_identify_t) == 528, "SENDCMDOUT_Identify size mismatch");
static_assert(sizeof(qmpc_hdd_srb_io_control_t) == 28, "SRB_IO_CONTROL size mismatch");
static_assert(sizeof(qmpc_hdd_id_sector_t) == 256, "IDSECTOR size mismatch");
static_assert(sizeof(qmpc_hdd_send_cmd_out_ide_t) == 272, "SENDCMDOUTPARAMS_IDE size mismatch");
static_assert(sizeof(qmpc_hdd_scsi_payload_t) == 0x211, "SCSI_PAYLOAD size mismatch");
static_assert(sizeof(qmpc_hdd_ide_scsi_data_t) == 28 + 0x211, "IDE_SCSI_DATA size mismatch");
static_assert(sizeof(qmpc_hdd_smart_params_io_t) == 0x221, "params_io_t size mismatch");
static_assert(sizeof(qmpc_hdd_storage_property_query_t) == 12, "STORAGE_PROPERTY_QUERY size mismatch");
static_assert(sizeof(qmpc_hdd_storage_device_descriptor_t) == 40, "STORAGE_DEVICE_DESCRIPTOR size mismatch");
static_assert(offsetof(qmpc_hdd_storage_device_descriptor_t, ProductIdOffset) == 16,
              "ProductIdOffset offset mismatch");
static_assert(offsetof(qmpc_hdd_storage_device_descriptor_t, ProductRevisionOffset) == 20,
              "ProductRevisionOffset offset mismatch");
static_assert(offsetof(qmpc_hdd_storage_device_descriptor_t, SerialNumberOffset) == 24,
              "SerialNumberOffset offset mismatch");
