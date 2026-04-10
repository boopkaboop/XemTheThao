module.exports = {
  apps: [
    {
      name: "xemthethao",
      script: "./app_xemthethao",
      instances: 1,
      exec_mode: "fork",
      max_memory_restart: "512M",
      max_restarts: 10,
      min_uptime: "10s",
      autorestart: true,
      restart_delay: 2000,
      kill_timeout: 5000,
      listen_timeout: 8000,
      env: {
        SERVER_PORT: "1253"
      },
      env_production: {
        SERVER_PORT: "1253",
        GIN_MODE: "release"
      },
      out_file: "/dev/null",
      error_file: "/dev/null",
      log_date_format: "YYYY-MM-DD HH:mm:ss.SSS Z",
      merge_logs: true
    }
  ]
};
