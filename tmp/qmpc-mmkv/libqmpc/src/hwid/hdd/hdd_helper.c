#include "./hdd_helper.h"

#include <assert.h>
#include <ctype.h>

// Swap hi/lo bytes of each 16-bit word; used by ConvertToString.
static void qmpc_flip_string(cstr* str) {
  const isize_t n = cstr_size(str);
  assert((n & 1) == 0);

  isize_t actual_len = 0;

  char* p = cstr_data(str);
  const char* p_end = p + n;

  while (p + 1 < p_end) {
    c_swap(&p[0], &p[1]);
    if (p[0] == 0) break;
    ++actual_len;
    if (p[1] == 0) break;
    ++actual_len;
    p += 2;
  }
  cstr_resize(str, actual_len, '\0');
}

// ConvertToString (diskid32.cpp): ATA IDENTIFY field by word indices, on the raw byte buffer.
void qmpc_cstr_from_identify(cstr* result, const char* str, const isize_t start, const isize_t end) {
  if (result == nullptr || str == nullptr || start < 0 || end < start) {
    if (result != nullptr) cstr_clear(result);
    return;
  }
  // Indices are IDENTIFY word offsets (same as diskid32); each word is 2 LE bytes.
  const isize_t len = (end - start + 1) * 2;
  cstr_assign_n(result, str + start * 2, len);

  qmpc_flip_string(result);

  // Cut off trailing blanks (ConvertToString: index > 0, so buf[0] is never cleared).
  auto sv = cstr_sv(result);
  while (sv.size > 1 && isspace((unsigned char)sv.buf[sv.size - 1])) --sv.size;
  cstr_resize(result, sv.size, '\0');
}

// ConvertToString (diskid32.cpp): ATA IDENTIFY field by word indices, on the raw byte buffer.
cstr qmpc_cstr_from_identify_str(const char* str, const isize_t start, const isize_t end) {
  cstr result = cstr_init();
  qmpc_cstr_from_identify(&result, str, start, end);
  return result;
}
