package types

import (
	"api/src/database"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

// same shape as the "type" of a node (id/base/restrictions, resolved through
// the type inheritance chain) plus the name of the requested type
type TypeDetails struct {
	TypeId       string         `json:"type_id"`
	BaseTypeId   string         `json:"base_type_id"`
	Name         string         `json:"name"`
	Base         string         `json:"base"`
	Restrictions map[string]any `json:"restrictions"`
}

// @BasePath /api/:ruleset_id/type/:id
// Nodes godoc
// @Summary Types - get one type
// @Schemes
// @Description get a type of the ruleset: its base type and its restrictions merged along the inheritance chain. Types referenced by id in the restrictions (interface, list item type...) can be fetched with this same route.
// @Tags types
// @Produce json
// @Success 200 {object} TypeDetails
// @Failure 400 {object} map[string]string "invalid type id"
// @Failure 404 {object} map[string]string "type not found in this ruleset"
// @Router /api/:ruleset_id/type/:id [get]
func GetType(c *gin.Context) {
	rulesetID := c.Param("ruleset_id")
	typeID := c.Param("id")

	var raw []byte
	err := database.Db.QueryRow(`
		SELECT (
			COALESCE(get_base_type_json(t.id), '{}'::jsonb)
			|| jsonb_build_object('name', t.name)
		)::text
		FROM types t
		WHERE t.id = $1 AND t.ruleset_id = $2
	`, typeID, rulesetID).Scan(&raw)

	if err != nil {
		var pqErr *pq.Error
		switch {
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{"error": "type not found in this ruleset"})
		case errors.As(err, &pqErr) && pqErr.Code == "22P02": // invalid uuid text
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid type id or ruleset id"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	var res TypeDetails
	if err := json.Unmarshal(raw, &res); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid type payload from database"})
		return
	}
	c.JSON(http.StatusOK, res)
}
