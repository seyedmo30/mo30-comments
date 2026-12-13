package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var mo30PagePaths = []string{
	"devlog/agile_manifest/",
	"devlog/architecture/",
	"devlog/architecture_hexagonal_onion_clean/",
	"devlog/atlas/",
	"devlog/business_experience/",
	"devlog/cache/",
	"devlog/career/",
	"devlog/clean_architecture_book/",
	"devlog/clickhouse_airflow/",
	"devlog/design-pattern/",
	"devlog/devops/",
	"devlog/distributed-system-communication/",
	"devlog/distributed-system-design-terms/",
	"devlog/distributed-system-parts/",
	"devlog/distributed-system-transactions/",
	"devlog/docker/",
	"devlog/domain-driven-design/",
	"devlog/elasticsearch/",
	"devlog/elk_dev_tools/",
	"devlog/free/",
	"devlog/front-end/",
	"devlog/git/",
	"devlog/godot-export/",
	"devlog/golang-0-goroutines/",
	"devlog/golang-1-sync/",
	"devlog/golang-2-concurrency-pattern/",
	"devlog/golang-3-context/",
	"devlog/golang-4-basic/",
	"devlog/golang-6-reflect-runtime/",
	"devlog/golang-7-oop/",
	"devlog/golang-8-pointer/",
	"devlog/golang-bytes-buffer-reader-writer/",
	"devlog/golang-config-envs/",
	"devlog/golang-conventional-package-/",
	"devlog/golang-data-structures/",
	"devlog/golang-encrypt/",
	"devlog/golang-error/",
	"devlog/golang-grpc-websocket/",
	"devlog/golang-interface/",
	"devlog/golang_live_code/",
	"devlog/golang_log/",
	"devlog/golang_makefile/",
	"devlog/golang_models_repository/",
	"devlog/golang_notes/",
	"devlog/golang_organizing_module/",
	"devlog/golang_performance_clean_reusable/",
	"devlog/golang_test/",
	"devlog/http/",
	"devlog/ide-bootstrap-os/",
	"devlog/",
	"devlog/init_config_project/",
	"devlog/interview/",
	"devlog/interview_cdc/",
	"devlog/interview_live_code/",
	"devlog/interview_system_design/",
	"devlog/kafka/",
	"devlog/kubernetes/",
	"devlog/linux/",
	"devlog/minio/",
	"devlog/mongo/",
	"devlog/network/",
	"devlog/pgplsql/",
	"devlog/pgres_explain_stat_metric_performance/",
	"devlog/postgres-advance/",
	"devlog/postgres-analysis/",
	"devlog/postgres_advance/",
	"devlog/postgres_basic/",
	"devlog/postgres_interview/",
	"devlog/postgres_locks/",
	"devlog/postgres_replication/",
	"devlog/postgres_roadmap/",
	"devlog/postman/",
	"devlog/product_methodology_jira_sprint_document/",
	"devlog/resume/",
	"devlog/solid/",
	"devlog/terminology/",
}

func mo30Pages(ctx context.Context) error {
	for _, path := range mo30PagePaths {
		if _, _, err := model.FirstOrCreate[models.Page](ctx,
			db.Values{"url": "https://www.mo30.ir/" + path}, nil); err != nil {
			return err
		}
	}
	return nil
}
