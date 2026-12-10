package typegeneration

import (
	"api/src/controllers/shared_types"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func generateDictionary(restriction shared_types.DictionaryRestrictions, ctx *gin.Context, staticValues shared_types.ComponentMap) (json.RawMessage, int, error) {
	if restriction.Interface == nil {
		return json.RawMessage(`{"daydaydayjust":"fausse richesse","bm/audi":"fausse richesse","marco mouli":"fausse richesse","royalup/ap":"mega fausse richesse"}`), http.StatusCreated, nil
	}

	dict := make(map[string]json.RawMessage, len(*restriction.Interface))
	for key, typeID := range *restriction.Interface {
		valueMap, code, err := GenerateTypesByIds(ctx, []string{typeID}, staticValues)
		if err != nil {
			return nil, code, fmt.Errorf("error generating dictionary field %s: %w", key, err)
		}
		dict[key] = valueMap[typeID]
	}

	res, err := json.Marshal(dict)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return res, http.StatusCreated, nil
}
