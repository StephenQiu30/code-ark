// Package codeark provides embedded service templates for the Code Ark CLI.
package codeark

import "embed"

// ServicesFS embeds whitelisted Compose templates, .env.example files, and
// initialization assets from services/. Runtime .env files, data directories,
// and logs are intentionally excluded.
//
//go:embed services/*/docker-compose.yml services/*/.env.example services/*/README.md
//go:embed services/*/*.sql services/*/*.yml services/*/*.sh
//go:embed services/elastic-start-local/config services/elastic-start-local/elasticsearch
//go:embed services/monitoring-start-local/grafana services/monitoring-start-local/prometheus
//go:embed all:services/mysql-start-lcoal/mysql-init
//go:embed services/pgsql-start-local/pgsql-init
//go:embed services/rocketmq-start-local/conf
//go:embed services/seata-start-local/seata-config
//go:embed services/temporal-start-local/dynamicconfig services/temporal-start-local/scripts
var ServicesFS embed.FS
