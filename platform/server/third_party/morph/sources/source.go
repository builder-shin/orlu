package sources

import (
	"github.com/builder-shin/orlu/platform/server/third_party/morph/models"
)

type Source interface {
	Migrations() (migrations []*models.Migration)
}
