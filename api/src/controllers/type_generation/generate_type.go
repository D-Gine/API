package typegeneration

import (
	"api/src/controllers/shared_types"
	"api/src/database"
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type GenerationInfos struct {
	Script       *string         `json:"script,omitempty"`
	TypeName     string          `json:"type_name"`
	Restrictions json.RawMessage `json:"restrictions"`
}

func GenerateTypesByIds(
	ctx *gin.Context,
	toGenerate []string,
	components shared_types.ComponentMap,
) (shared_types.TypeValueMap, int, error) {
	rows, err := database.Db.Query(`
			SELECT
				to_generate.id,
				tg.script,
				tg.type_name,
				tg.restrictions
			FROM unnest($1::uuid[]) AS to_generate(id)
			JOIN type_generation(to_generate.id) tg ON 1 = 1
	`, pq.Array(toGenerate))
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	defer database.CloseRows(rows)

	return GenerateRowTypes(ctx, components, rows)
}

func GenerateKnownedType(ctx *gin.Context, staticValues shared_types.ComponentMap, infos GenerationInfos) (json.RawMessage, int, error) {
	if infos.Script != nil {
		return ScriptingGeneration(ctx, staticValues, infos)
	}
	return BaseTypeGeneration(ctx, staticValues, infos)
}

func GenerateRowTypes(
	ctx *gin.Context,
	components shared_types.ComponentMap,
	rows *sql.Rows,
) (generated shared_types.TypeValueMap, code int, err error) {

	generated = make(shared_types.TypeValueMap)
	for rows.Next() {
		var result GenerationInfos
		var type_id string
		if err = rows.Scan(&type_id, &result.Script, &result.TypeName, &result.Restrictions); err != nil {
			code = http.StatusInternalServerError
			return
		}
		var value json.RawMessage
		value, code, err = GenerateKnownedType(ctx, components, result)
		if err != nil {
			return
		}
		generated[type_id] = value
	}
	if err = rows.Err(); err != nil {
		code = http.StatusInternalServerError
		return
	}
	return
}
