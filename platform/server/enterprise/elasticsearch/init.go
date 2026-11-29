// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.enterprise for license information.

package elasticsearch

import (
	"github.com/builder-shin/orlu/platform/server/enterprise/elasticsearch/elasticsearch"
	"github.com/builder-shin/orlu/platform/server/enterprise/elasticsearch/opensearch"

	"github.com/builder-shin/orlu/platform/server/channels/app"
	"github.com/builder-shin/orlu/platform/server/channels/app/platform"
	ejobs "github.com/builder-shin/orlu/platform/server/einterfaces/jobs"
	"github.com/builder-shin/orlu/platform/server/platform/services/searchengine"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

func init() {
	platform.RegisterElasticsearchInterface(func(s *platform.PlatformService) searchengine.SearchEngineInterface {
		if *s.Config().ElasticsearchSettings.Backend == model.ElasticsearchSettingsESBackend {
			return &elasticsearch.ElasticsearchInterfaceImpl{Platform: s}
		}
		return &opensearch.OpensearchInterfaceImpl{Platform: s}
	})
	app.RegisterJobsElasticsearchIndexerInterface(func(s *app.Server) ejobs.IndexerJobInterface {
		if *s.Config().ElasticsearchSettings.Backend == model.ElasticsearchSettingsESBackend {
			return &elasticsearch.ElasticsearchIndexerInterfaceImpl{Server: s}
		}
		return &opensearch.OpensearchIndexerInterfaceImpl{Server: s}
	})
	app.RegisterJobsElasticsearchAggregatorInterface(func(s *app.Server) ejobs.ElasticsearchAggregatorInterface {
		if *s.Config().ElasticsearchSettings.Backend == model.ElasticsearchSettingsESBackend {
			return &elasticsearch.ElasticsearchAggregatorInterfaceImpl{Server: s}
		}
		return &opensearch.OpensearchAggregatorInterfaceImpl{Server: s}
	})
}
