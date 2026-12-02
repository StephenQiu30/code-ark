package catalog

import (
	"fmt"
	"slices"
)

// ProbeKind identifies the lightweight native Go readiness probe.
type ProbeKind string

const (
	ProbeTCP   ProbeKind = "tcp"
	ProbeHTTP  ProbeKind = "http"
	ProbeRedis ProbeKind = "redis"
)

// EnvRule describes an environment variable key to auto-generate if missing.
type EnvRule struct {
	Key         string `json:"key"`
	Kind        string `json:"kind"` // "password", "base64_32", "hex_32", "literal"
	Default     string `json:"default,omitempty"`
	Description string `json:"description"`
}

// ServiceSpec defines one Code Ark local service template.
type ServiceSpec struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Category     string    `json:"category"`
	DirName      string    `json:"dirName"`
	Summary      string    `json:"summary"`
	Ports        []int     `json:"ports"`
	DependsOn    []string  `json:"dependsOn,omitempty"`
	ProbeKind    ProbeKind `json:"probeKind"`
	ProbeTarget  string    `json:"probeTarget"`
	NeedsEnv     bool      `json:"needsEnv"`
	EnvRules     []EnvRule `json:"envRules,omitempty"`
	HostEndpoint string    `json:"hostEndpoint"`
	ContainerNet string    `json:"containerEndpoint"`
}

// SceneSpec defines a curated one-click preset of services.
type SceneSpec struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Services    []string `json:"services"`
}

var services = []ServiceSpec{
	{
		ID: "pgsql", Name: "PostgreSQL 18", Category: "数据与存储", DirName: "pgsql-start-local",
		Summary: "关系型数据库、SQL 与初始化脚本", Ports: []int{5432},
		ProbeKind: ProbeTCP, ProbeTarget: "127.0.0.1:5432", NeedsEnv: true,
		EnvRules: []EnvRule{
			{Key: "PGSQL_USER", Kind: "literal", Default: "user", Description: "数据库用户"},
			{Key: "PGSQL_PASSWORD", Kind: "password", Description: "数据库密码"},
			{Key: "PGSQL_DATABASE", Kind: "literal", Default: "test_db", Description: "默认数据库"},
		},
		HostEndpoint: "127.0.0.1:5432", ContainerNet: "pgsql-start-dev:5432",
	},
	{
		ID: "mysql", Name: "MySQL 8.4", Category: "数据与存储", DirName: "mysql-start-lcoal",
		Summary: "关系型数据库与应用联调", Ports: []int{3306},
		ProbeKind: ProbeTCP, ProbeTarget: "127.0.0.1:3306", NeedsEnv: true,
		EnvRules: []EnvRule{
			{Key: "MYSQL_ROOT_PASSWORD", Kind: "password", Description: "Root 密码"},
			{Key: "MYSQL_DATABASE", Kind: "literal", Default: "app_dev", Description: "默认业务库"},
		},
		HostEndpoint: "127.0.0.1:3306", ContainerNet: "mysql:3306",
	},
	{
		ID: "redis", Name: "Redis", Category: "数据与存储", DirName: "redis-start-local",
		Summary: "缓存、分布式锁与消息实验（AOF 持久化）", Ports: []int{6379},
		ProbeKind: ProbeRedis, ProbeTarget: "127.0.0.1:6379", NeedsEnv: false,
		HostEndpoint: "127.0.0.1:6379", ContainerNet: "redis:6379",
	},
	{
		ID: "minio", Name: "MinIO", Category: "数据与存储", DirName: "minio-start-local",
		Summary: "S3 兼容对象存储与管理控制台", Ports: []int{9000, 9001},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:9000/minio/health/live", NeedsEnv: true,
		EnvRules: []EnvRule{
			{Key: "MINIO_ROOT_USER", Kind: "literal", Default: "minio", Description: "管理员账号"},
			{Key: "MINIO_ROOT_PASSWORD", Kind: "password", Description: "管理员密码"},
		},
		HostEndpoint: "http://127.0.0.1:9000 (Console :9001)", ContainerNet: "http://minio:9000",
	},
	{
		ID: "kafka", Name: "Kafka + Kafka UI", Category: "消息、工作流与调度", DirName: "kafka-start-local",
		Summary: "事件流、主题与消费者组观察", Ports: []int{9092, 19000},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:19000", NeedsEnv: false,
		HostEndpoint: "127.0.0.1:9092 (UI :19000)", ContainerNet: "kafka:9092",
	},
	{
		ID: "canal", Name: "Canal Server", Category: "消息、工作流与调度", DirName: "canal-start-local",
		Summary: "复用 MySQL，订阅 ROW binlog 变更", Ports: []int{11111}, DependsOn: []string{"mysql"},
		ProbeKind: ProbeTCP, ProbeTarget: "127.0.0.1:11111", NeedsEnv: true,
		EnvRules: []EnvRule{
			{Key: "CANAL_MYSQL_USER", Kind: "literal", Default: "canal", Description: "复制账号"},
			{Key: "CANAL_MYSQL_PASSWORD", Kind: "password", Description: "复制密码"},
		},
		HostEndpoint: "127.0.0.1:11111", ContainerNet: "canal-server:11111",
	},
	{
		ID: "rabbitmq", Name: "RabbitMQ", Category: "消息、工作流与调度", DirName: "rabbitmq-start-lcoal",
		Summary: "AMQP 消息队列与管理控制台", Ports: []int{5672, 15672},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:15672", NeedsEnv: true,
		EnvRules: []EnvRule{
			{Key: "RABBITMQ_DEFAULT_USER", Kind: "literal", Default: "admin", Description: "默认用户"},
			{Key: "RABBITMQ_DEFAULT_PASS", Kind: "password", Description: "默认密码"},
		},
		HostEndpoint: "amqp://127.0.0.1:5672 (UI :15672)", ContainerNet: "amqp://rabbitmq:5672",
	},
	{
		ID: "rocketmq", Name: "RocketMQ", Category: "消息、工作流与调度", DirName: "rocketmq-start-local",
		Summary: "NameServer、Broker 与 Console", Ports: []int{15876, 15909, 15911, 15912, 18180},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:18180", NeedsEnv: false,
		HostEndpoint: "127.0.0.1:15876 (Console :18180)", ContainerNet: "rmqnamesrv:9876",
	},
	{
		ID: "temporal", Name: "Temporal + UI", Category: "消息、工作流与调度", DirName: "temporal-start-local",
		Summary: "持久化工作流引擎；复用 PostgreSQL", Ports: []int{7233, 18080}, DependsOn: []string{"pgsql"},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:18080", NeedsEnv: true,
		HostEndpoint: "127.0.0.1:7233 (UI :18080)", ContainerNet: "temporal:7233",
	},
	{
		ID: "xxjob", Name: "XXL-Job", Category: "消息、工作流与调度", DirName: "xxjob-start-local",
		Summary: "分布式任务调度中心；需 MySQL", Ports: []int{18081}, DependsOn: []string{"mysql"},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:18081/xxl-job-admin", NeedsEnv: true,
		HostEndpoint: "http://127.0.0.1:18081/xxl-job-admin", ContainerNet: "http://xxl-job-admin:8080/xxl-job-admin",
	},
	{
		ID: "nacos", Name: "Nacos", Category: "治理、搜索与观测", DirName: "nacos-start-local",
		Summary: "服务注册与配置中心", Ports: []int{8840, 8848, 9848, 9849, 9850},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:8848/nacos/v1/console/health/readiness", NeedsEnv: true,
		EnvRules: []EnvRule{
			{Key: "NACOS_AUTH_TOKEN", Kind: "base64_32", Description: "Base64 签名密钥"},
			{Key: "NACOS_AUTH_IDENTITY_KEY", Kind: "literal", Default: "serverIdentity", Description: "节点标识键"},
			{Key: "NACOS_AUTH_IDENTITY_VALUE", Kind: "hex_32", Description: "节点标识值"},
		},
		HostEndpoint: "http://127.0.0.1:8848/nacos", ContainerNet: "http://nacos:8848/nacos",
	},
	{
		ID: "sentinel", Name: "Sentinel", Category: "治理、搜索与观测", DirName: "sentinel-start-local",
		Summary: "流控、熔断与规则实验", Ports: []int{8858, 8719},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:8858", NeedsEnv: false,
		HostEndpoint: "http://127.0.0.1:8858", ContainerNet: "http://sentinel:8858",
	},
	{
		ID: "seata", Name: "Seata", Category: "治理、搜索与观测", DirName: "seata-start-local",
		Summary: "分布式事务；需 MySQL 元数据表", Ports: []int{7091, 8091}, DependsOn: []string{"mysql"},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:7091", NeedsEnv: true,
		HostEndpoint: "127.0.0.1:8091 (Console :7091)", ContainerNet: "seata-server:8091",
	},
	{
		ID: "elastic", Name: "Elastic Stack", Category: "治理、搜索与观测", DirName: "elastic-start-local",
		Summary: "Elasticsearch + IK 分词 + Logstash + Kibana（需 >= 6GB 内存）", Ports: []int{9200, 5601, 5044},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:9200", NeedsEnv: true,
		HostEndpoint: "http://127.0.0.1:9200 (Kibana :5601)", ContainerNet: "http://elasticsearch:9200",
	},
	{
		ID: "milvus", Name: "Milvus Standalone", Category: "治理、搜索与观测", DirName: "milvus-start-local",
		Summary: "向量索引与相似性检索，内置 etcd 与 WebUI", Ports: []int{19530, 9091},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:9091/healthz",
		HostEndpoint: "http://127.0.0.1:19530", ContainerNet: "http://milvus:19530",
	},
	{
		ID: "monitoring", Name: "Prometheus + Grafana", Category: "治理、搜索与观测", DirName: "monitoring-start-local",
		Summary: "指标采集、告警与仪表盘", Ports: []int{19090, 13000},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:13000/api/health", NeedsEnv: false,
		HostEndpoint: "http://127.0.0.1:13000 (Prometheus :19090)", ContainerNet: "http://prometheus:9090",
	},
	{
		ID: "rsshub", Name: "RSSHub", Category: "内容与搜索 API", DirName: "rsshub-start-local",
		Summary: "RSS 路由服务（Chromium bundled）", Ports: []int{1200},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:1200", NeedsEnv: true,
		HostEndpoint: "http://127.0.0.1:1200", ContainerNet: "http://rsshub:1200",
	},
	{
		ID: "searxng", Name: "SearXNG", Category: "内容与搜索 API", DirName: "searxng-start-local",
		Summary: "聚合搜索与 JSON API", Ports: []int{8888},
		ProbeKind: ProbeHTTP, ProbeTarget: "http://127.0.0.1:8888", NeedsEnv: true,
		EnvRules: []EnvRule{
			{Key: "SEARXNG_SECRET", Kind: "hex_32", Description: "SearXNG 会话密钥"},
		},
		HostEndpoint: "http://127.0.0.1:8888", ContainerNet: "http://searxng:8080",
	},
}

var scenes = []SceneSpec{
	{ID: "backend-mysql", Name: "轻量后端开发（MySQL 栈）", Description: "Spring Boot / Node / Go 常见接口与文件上传联调", Services: []string{"mysql", "redis", "minio"}},
	{ID: "backend-pgsql", Name: "现代后端 / AI 应用底座", Description: "Python FastAPI / Next.js / AI Agent 数据底座", Services: []string{"pgsql", "redis", "minio"}},
	{ID: "java-microservices", Name: "Java 微服务标准套组", Description: "Spring Cloud Alibaba 服务注册、配置中心与流控实验", Services: []string{"mysql", "redis", "nacos", "sentinel"}},
	{ID: "java-distributed", Name: "分布式事务与任务调度", Description: "分布式事务与定时任务调度联调", Services: []string{"mysql", "seata", "xxjob"}},
	{ID: "workflow-temporal", Name: "持久化工作流引擎", Description: "Temporal SDK 工作流与 UI 调试", Services: []string{"pgsql", "temporal"}},
	{ID: "cdc-messaging", Name: "MySQL 增量同步与事件流", Description: "数据变更订阅与异步事件流实验", Services: []string{"mysql", "canal", "kafka"}},
	{ID: "search-observability", Name: "全文检索与可观测性", Description: "Prometheus + Grafana 监控看板（按需可加 Elastic）", Services: []string{"monitoring"}},
}

// ListServices returns all service specifications.
func ListServices() []ServiceSpec {
	out := make([]ServiceSpec, len(services))
	copy(out, services)
	return out
}

// ListScenes returns all curated preset scenes.
func ListScenes() []SceneSpec {
	out := make([]SceneSpec, len(scenes))
	copy(out, scenes)
	return out
}

// FindService looks up a service by ID.
func FindService(id string) (ServiceSpec, bool) {
	for _, s := range services {
		if s.ID == id {
			return s, true
		}
	}
	return ServiceSpec{}, false
}

// FindScene looks up a scene by ID.
func FindScene(id string) (SceneSpec, bool) {
	for _, s := range scenes {
		if s.ID == id {
			return s, true
		}
	}
	return SceneSpec{}, false
}

// ResolveOrder expands service or scene IDs into a deduplicated, topologically sorted list of services.
func ResolveOrder(targets []string) ([]ServiceSpec, error) {
	var ordered []ServiceSpec
	visited := map[string]bool{}
	visiting := map[string]bool{}

	var visit func(id string) error
	visit = func(id string) error {
		if visited[id] {
			return nil
		}
		if visiting[id] {
			return fmt.Errorf("circular dependency detected at %q", id)
		}
		svc, ok := FindService(id)
		if !ok {
			return fmt.Errorf("unknown service or scene %q", id)
		}
		visiting[id] = true
		for _, dep := range svc.DependsOn {
			if err := visit(dep); err != nil {
				return err
			}
		}
		visiting[id] = false
		visited[id] = true
		ordered = append(ordered, svc)
		return nil
	}

	for _, t := range targets {
		if sc, ok := FindScene(t); ok {
			for _, id := range sc.Services {
				if err := visit(id); err != nil {
					return nil, err
				}
			}
			continue
		}
		if err := visit(t); err != nil {
			return nil, err
		}
	}

	// Ensure deterministic order if independent roots were requested.
	_ = slices.Clip(ordered)
	return ordered, nil
}
