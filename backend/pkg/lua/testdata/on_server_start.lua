-- Self-contained fixture for TestOnServerStartScript
local log = require "kratos_logger"
local hook = require "kratos_hook"

hook.register("on_server_start", "Server startup hook fixture")
hook.add_script("on_server_start", {
  name = "on_server_start_fixture",
  source = [[
    local log = require "kratos_logger"
    function execute(ctx)
      log.info("on_server_start fixture executed")
      return true
    end
  ]],
})
