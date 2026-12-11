#pragma once

#include <libqmpc/export.h>

#include <stc/cstr.h>
#include <stdint.h>

#ifdef _WIN32
#include <windows.h>

typedef typeof(DeviceIoControl)* ioctl_t;
typedef HANDLE QMPC_DEVICE;
typedef BOOL qmpc_ioctl_bool_t;
typedef DWORD qmpc_ioctl_dword_t;
typedef LPOVERLAPPED qmpc_ioctl_overlapped_t;
#define QMPC_IOCTL_CALL WINAPI
#else
typedef void* QMPC_DEVICE;
typedef bool qmpc_ioctl_bool_t;
typedef uint32_t qmpc_ioctl_dword_t;
typedef void* qmpc_ioctl_overlapped_t;
#define QMPC_IOCTL_CALL
typedef qmpc_ioctl_bool_t (*ioctl_t)(QMPC_DEVICE, qmpc_ioctl_dword_t, void*, qmpc_ioctl_dword_t, void*,
                                     qmpc_ioctl_dword_t, qmpc_ioctl_dword_t*, qmpc_ioctl_overlapped_t);
#endif

typedef struct {
  ioctl_t ioctl_;

  cstr s1_serial;
  cstr s2_model;
  cstr s3_revision;
} qmpc_hwid_hdd_id_t;

static inline void qmpc_hwid_hdd_id_init(qmpc_hwid_hdd_id_t* self) {
  self->ioctl_ = nullptr;
  self->s1_serial = cstr_init();
  self->s2_model = cstr_init();
  self->s3_revision = cstr_init();
}

static inline void qmpc_hwid_hdd_id_deinit(qmpc_hwid_hdd_id_t* self) {
  cstr_drop(&self->s1_serial);
  cstr_drop(&self->s2_model);
  cstr_drop(&self->s3_revision);
}

static inline void qmpc_hwid_hdd_id_reset(qmpc_hwid_hdd_id_t* self) {
  cstr_clear(&self->s1_serial);
  cstr_clear(&self->s2_model);
  cstr_clear(&self->s3_revision);
}

QMPC_API bool qmpc_hwid_hdd_id_1_read_with_admin(qmpc_hwid_hdd_id_t* self, QMPC_DEVICE device, const int drive_id);
QMPC_API bool qmpc_hwid_hdd_id_2_read_ide_via_scsi(qmpc_hwid_hdd_id_t* self, QMPC_DEVICE device, const int drive_id);
QMPC_API bool qmpc_hwid_hdd_id_3_read_without_admin(qmpc_hwid_hdd_id_t* self, QMPC_DEVICE device, const int drive_id);
QMPC_API bool qmpc_hwid_hdd_id_4_read_ide_via_smart(qmpc_hwid_hdd_id_t* self, QMPC_DEVICE device, const int drive_id);
