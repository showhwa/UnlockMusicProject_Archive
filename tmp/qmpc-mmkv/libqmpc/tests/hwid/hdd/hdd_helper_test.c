#include <stdio.h>
#include <string.h>

#include <stc/cstr.h>

#include "hwid/hdd/hdd_helper.h"

#define CHECK(expr)                                                    \
  do {                                                                 \
    if (!(expr)) {                                                     \
      fprintf(stderr, "line %d: CHECK failed: %s\n", __LINE__, #expr); \
      return 1;                                                        \
    }                                                                  \
  } while (0)

#define CHECK_CSTR_EQ(actual, expected)                                                      \
  do {                                                                                       \
    const char* _got = cstr_str(&(actual));                                                  \
    if (strcmp(_got, (expected)) != 0) {                                                     \
      fprintf(stderr, "line %d: expected \"%s\", got \"%s\"\n", __LINE__, (expected), _got); \
      return 1;                                                                              \
    }                                                                                        \
  } while (0)

/** Store a logical string at IDENTIFY word `start` as on-disk byte-swapped pairs. */
static void store_identify_field(char* identify, isize_t start, const char* logical, isize_t n_words) {
  char* dst = identify + start * 2;
  const isize_t len = n_words * 2;
  for (isize_t i = 0; i + 1 < len; i += 2) {
    dst[i] = logical[i + 1];
    dst[i + 1] = logical[i];
  }
}

static int test_identify(void) {
  char identify[94] = {0};

  store_identify_field(identify, 10, "WD-WMC1T042596      ", 10);
  store_identify_field(identify, 27, "WDC WD10EZEX-00BN5A0                   ", 20);
  store_identify_field(identify, 23, "01.01A01", 4);

  c_with(cstr s = qmpc_cstr_from_identify_str(identify, 10, 19), cstr_drop(&s)) { CHECK_CSTR_EQ(s, "WD-WMC1T042596"); }
  c_with(cstr s = qmpc_cstr_from_identify_str(identify, 27, 46), cstr_drop(&s)) {
    CHECK_CSTR_EQ(s, "WDC WD10EZEX-00BN5A0");
  }
  c_with(cstr s = qmpc_cstr_from_identify_str(identify, 23, 26), cstr_drop(&s)) { CHECK_CSTR_EQ(s, "01.01A01"); }

  // ConvertToString leaves a lone leading space if the field is all spaces (index > 0).
  char spaces[2] = {' ', ' '};
  c_with(cstr s = qmpc_cstr_from_identify_str(spaces, 0, 0), cstr_drop(&s)) {
    CHECK(cstr_size(&s) == 1);
    CHECK(cstr_str(&s)[0] == ' ');
  }

  // Word byte-swap hits NUL on p[0] (even index) or p[1] (odd index).
  char nul_hi[4] = {'B', 'A', 'D', '\0'};
  c_with(cstr s = qmpc_cstr_from_identify_str(nul_hi, 0, 1), cstr_drop(&s)) { CHECK_CSTR_EQ(s, "AB"); }
  char nul_first[2] = {'A', '\0'};
  c_with(cstr s = qmpc_cstr_from_identify_str(nul_first, 0, 0), cstr_drop(&s)) { CHECK_CSTR_EQ(s, ""); }
  char nul_lo[4] = {'B', 'A', '\0', 'C'};
  c_with(cstr s = qmpc_cstr_from_identify_str(nul_lo, 0, 1), cstr_drop(&s)) { CHECK_CSTR_EQ(s, "ABC"); }

  // Invalid / reversed word bounds should produce an empty string without OOB.
  c_with(cstr s = qmpc_cstr_from_identify_str(identify, 5, 2), cstr_drop(&s)) { CHECK_CSTR_EQ(s, ""); }
  c_with(cstr s = qmpc_cstr_from_identify_str(nullptr, 0, 1), cstr_drop(&s)) { CHECK_CSTR_EQ(s, ""); }

  puts("identify (ConvertToString) vectors passed.");
  return 0;
}
int main(int argc, char* argv[]) {
  if (argc == 2 && strcmp(argv[1], "identify") == 0) return test_identify();
  CHECK(argc == 1);
  CHECK(test_identify() == 0);
  puts("HDD helper unit tests passed.");
  return 0;
}
