#include "src/commands.h"

#include <libqmpc/log.h>

#define FMT_QUOTED_TEXT "\"%s\""

int qmpc_command_system_id([[maybe_unused]] const qmpc_command_args* args) {
  qmpc_log_info("System Property:");
  qmpc_log_info("  system: " FMT_QUOTED_TEXT, "Linux");
  return 0;
}
