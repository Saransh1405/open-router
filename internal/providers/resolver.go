package providers

import (
	"database/sql"
)

const DefaultModel = "gpt-4o-mini"

type ModelResolver interface {
	ProviderForModel(model string) (providerName string, ok bool)
}

type Resolver struct {
	db *sql.DB
}

func NewPostgresResolver(db *sql.DB) *Resolver {
	return &Resolver{db: db}
}

func (r *Resolver) ProviderForModel(model string) (string, bool) {
	if model == "" {
		model = DefaultModel
	}

	var provider string
	query := `SELECT provider FROM model_provider_mapping WHERE model_name = $1`
	err := r.db.QueryRow(query, model).Scan(&provider)
	if err != nil {
		prefixQuery := `
			SELECT provider 
			FROM model_provider_mapping 
			WHERE $1 LIKE model_name || '%' 
			ORDER BY LENGTH(model_name) DESC 
			LIMIT 1
		`
		err = r.db.QueryRow(prefixQuery, model).Scan(&provider)
		if err != nil {
			return "", false
		}
	}

	return provider, true
}
