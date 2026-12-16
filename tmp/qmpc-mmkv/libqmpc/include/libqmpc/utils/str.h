#pragma once

#include <stdbool.h>
#include <string.h>

#include <stc/csview.h>

#ifdef _WIN32
#define qmpc_str_ieq(x, y) (_stricmp(x, y) == 0)
#define qmpc_str_ieqn(x, y, n) (_strnicmp(x, y, n) == 0)
#else
#include <strings.h>
#define qmpc_str_ieq(x, y) (strcasecmp(x, y) == 0)
#define qmpc_str_ieqn(x, y, n) (strncasecmp(x, y, n) == 0)
#endif

#define qmpc_str_eq(x, y) (strcmp(x, y) == 0)
#define qmpc_str_eqn(x, y, n) (strncmp(x, y, n) == 0)

static inline bool qmpc_str_eq_sv(csview x, csview y) {
  if (x.size != y.size || x.size < 0) return false;
  if (x.size == 0) return true;
  if (!x.buf || !y.buf) return false;
  return memcmp(x.buf, y.buf, (size_t)x.size) == 0;
}
