#pragma once

#include <stdint.h>
#include <stddef.h>

#include <stc/csview.h>

#define QMPC_MAC_UDID_LEN (40)

#define QMPC_MAC_UDID_DB_EKEY (1)

typedef void(qmpc_udid_enum_callback_t)(void* ctx, csview udid);

size_t qmpc_udid_enum_from_plist(const uint8_t* plist, size_t len, qmpc_udid_enum_callback_t* callback, void* ctx);

/**
 * Convert UDID to mmkv name and key.
 * Name is 5-9 chars, key is 16 chars (MD5 hash of the shifted UDID).
 *
 * @param name mmkv name output
 * @param key mmkv key output
 * @param udid udid input
 * @param db database id; use `QMPC_MAC_UDID_DB_EKEY` for mmkv ekey.
 * @return true if input is valid + conversion is successful; false otherwise.
 */
bool qmpc_udid_to_mmkv(cstr* name, cstr* key, const csview udid, uint32_t db);
