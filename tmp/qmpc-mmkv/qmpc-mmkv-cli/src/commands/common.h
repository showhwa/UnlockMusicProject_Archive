#pragma once

#include <stc/cstr.h>
#include <stc/csview.h>
#include "utils/mmkv_reader_adapter.h"

int qmpc_mmkv_dump(const char* output, csview path, csview key, const char* filter,
                   mmkv_reader_adapter_type_t adapter_type);
