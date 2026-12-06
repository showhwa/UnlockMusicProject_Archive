#include "src/commands.h"

#include <libqmpc/log.h>

#define FMT_QUOTED_TEXT "\"%s\""

int qmpc_command_system_id([[maybe_unused]] const qmpc_command_args* args) {
  qmpc_log_info("System Property:");
  qmpc_log_info("  system: " FMT_QUOTED_TEXT, "darwin");
  qmpc_log_error("not implemented");
  return 1;
}
