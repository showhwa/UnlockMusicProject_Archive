#pragma once

#include <stc/cstr.h>

#define MAX_DEVICE_PATH_LEN (32)

/** Internal: disk serial/model fingerprint used by system ID. */
cstr qmpc_hwid_disk(void);

/** Internal: network interface fingerprint used by system ID. */
cstr qmpc_hwid_network(void);
