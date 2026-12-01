#pragma once

// INTERNAL API: Helper functions for disk.c
#include <stc/cstr.h>
#include <stc/types.h>

/**
 * ConvertToString (diskid32.cpp): decode an ATA IDENTIFY string field.
 * `start`/`end` are inclusive word indices into the IDENTIFY sector (e.g. 10..19 serial).
 * Reads the raw byte buffer (no DWORD hop), flips adjacent pairs, trims trailing spaces
 * (first byte is never cleared, matching the reference).
 */
void qmpc_cstr_from_identify(cstr* result, const char* str, const isize_t start, const isize_t end);

cstr qmpc_cstr_from_identify_str(const char* str, const isize_t start, const isize_t end);

char* qmpc_flipAndCodeBytes(const char* str, int pos, int flip, char* buf);
