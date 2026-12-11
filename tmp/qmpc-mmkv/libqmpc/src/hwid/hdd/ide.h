#pragma once

#include <libqmpc/hwid/hdd.h>
#include "hwid/hdd/hdd_helper.h"

static inline void qmpc_hwid_hdd_id_from_ide_buffer(qmpc_hwid_hdd_id_t* self, const char* buffer) {
  qmpc_cstr_from_identify(&self->s1_serial, buffer, 10, 19);
  qmpc_cstr_from_identify(&self->s2_model, buffer, 27, 46);
  qmpc_cstr_from_identify(&self->s3_revision, buffer, 23, 26);
}
