package typegeneration

import (
	"api/src/controllers/shared_types"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"

	"github.com/gin-gonic/gin"
)

func generateList(restriction shared_types.ListRestrictions, ctx *gin.Context, staticValues shared_types.ComponentMap) (json.RawMessage, int, error) {
	min, max := 0, 30 // if no max max is 30 to avoid too much computation

	if restriction.MinLength != nil && *restriction.MinLength > 0 {
		min = *restriction.MinLength
	}
	if restriction.MaxLength != nil && *restriction.MaxLength > 0 {
		max = *restriction.MaxLength
	}
	size := rand.Intn(max-min) + min
	list := make([]json.RawMessage, size)
	for i := range list {
		value_map, code, err := GenerateTypesByIds(ctx, []string{restriction.Type}, staticValues)
		if err != nil {
			return nil, code, fmt.Errorf("error generating list subtype: %w", err)
		}
		list[i] = value_map[restriction.Type]
	}
	res, err := json.Marshal(list)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return res, http.StatusCreated, nil
}
