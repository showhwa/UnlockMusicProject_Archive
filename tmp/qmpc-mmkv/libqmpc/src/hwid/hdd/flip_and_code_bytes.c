#include "hdd_helper.h"

#include <ctype.h>

// The original implementation of flipAndCodeBytes, from diskid32.cpp.
// This function does not define the buffer size, it is dangerous to use.
// However, qmpc uses as it is and there are quirks that is required to keep the original behavior.
char* qmpc_flipAndCodeBytes(const char* str, int pos, int flip, char* buf) {
  int i;
  int j = 0;
  int k = 0;

  buf[0] = '\0';
  if (pos <= 0) return buf;

  if (!j) {
    char p = 0;

    // First try to gather all characters representing hex digits only.
    j = 1;
    k = 0;
    buf[k] = 0;
    for (i = pos; j && str[i] != '\0'; ++i) {
      char c = tolower(str[i]);

      if (isspace(c)) c = '0';

      ++p;
      buf[k] <<= 4;

      if (c >= '0' && c <= '9')
        buf[k] |= (unsigned char)(c - '0');
      else if (c >= 'a' && c <= 'f')
        buf[k] |= (unsigned char)(c - 'a' + 10);
      else {
        j = 0;
        break;
      }

      if (p == 2) {
        if (buf[k] != '\0' && !isprint(buf[k])) {
          j = 0;
          break;
        }
        ++k;
        p = 0;
        buf[k] = 0;
      }
    }
  }

  if (!j) {
    // There are non-digit characters, gather them as is.
    j = 1;
    k = 0;
    for (i = pos; j && str[i] != '\0'; ++i) {
      char c = str[i];

      if (!isprint(c)) {
        j = 0;
        break;
      }

      buf[k++] = c;
    }
  }

  if (!j) {
    // The characters are not there or are not printable.
    k = 0;
  }

  buf[k] = '\0';

  if (flip)
    // Flip adjacent characters
    for (j = 0; j < k; j += 2) {
      char t = buf[j];
      buf[j] = buf[j + 1];
      buf[j + 1] = t;
    }

  // Trim any beginning and end space
  i = j = -1;
  for (k = 0; buf[k] != '\0'; ++k) {
    if (!isspace(buf[k])) {
      if (i < 0) i = k;
      j = k;
    }
  }

  if ((i >= 0) && (j >= 0)) {
    for (k = i; (k <= j) && (buf[k] != '\0'); ++k) buf[k - i] = buf[k];
    buf[k - i] = '\0';
  }

  return buf;
}
