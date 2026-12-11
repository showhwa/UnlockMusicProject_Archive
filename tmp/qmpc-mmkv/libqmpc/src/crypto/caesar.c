#include <libqmpc/crypto/caesar.h>

static inline char caesar_byte(char c, int shift) {
  if ('0' <= c && c <= '9') {
    int s = ((shift % 10) + 10) % 10;
    return (char)(((int)(c - '0') + s) % 10 + '0');
  }
  if ('A' <= c && c <= 'Z') {
    int s = ((shift % 26) + 26) % 26;
    return (char)(((int)(c - 'A') + s) % 26 + 'A');
  }
  if ('a' <= c && c <= 'z') {
    int s = ((shift % 26) + 26) % 26;
    return (char)(((int)(c - 'a') + s) % 26 + 'a');
  }
  return (char)c;
}

void caesar(char* text, size_t len, int shift) {
  if (!text) return;
  for (size_t i = 0; i < len; ++i) {
    text[i] = caesar_byte(text[i], shift);
  }
}
