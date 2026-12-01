#pragma once

#include <libqmpc/hwid/hdd.h>

#include <stddef.h>
#include <stdint.h>

/* Output fixtures drop trailing 0x00. The stand-in zeros lpOutBuffer first, so those bytes stay 0. */

typedef struct {
  uint32_t code;
  const uint8_t* in; /* NULL and in_len 0: lpInBuffer must be NULL. */
  size_t in_len;
  const uint8_t* out;
  size_t out_len;
  bool ok; /* Return value of scripted_ioctl; false simulates DeviceIoControl failure. */
} ioctl_step;

typedef bool (*hdd_read_fn)(qmpc_hwid_hdd_id_t* self, QMPC_DEVICE device, const int drive_id);

typedef struct {
  const char* name;
  hdd_read_fn read;
  int drive_id;
  const ioctl_step* steps;
  size_t nsteps;
  bool expect_ok;
  const char* serial;
  const char* model;
  const char* revision;
} hdd_case;

int hdd_read_test_run_case(const hdd_case* spec);

static inline int hdd_read_test_run_cases(const hdd_case* cases, size_t ncases) {
  int failures = 0;
  for (size_t i = 0; i < ncases; i++) failures += hdd_read_test_run_case(&cases[i]);
  return failures;
}

int test_hdd1_read_with_admin(void);
int test_hdd2_read_ide_via_scsi(void);
int test_hdd3_read_without_admin(void);
int test_hdd4_read_smart(void);
