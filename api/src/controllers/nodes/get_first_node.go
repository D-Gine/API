package nodes

import (
	"api/src/database"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetFirstNode(ruleset_id string) (node NodeInfos, code int, err error) {
	var payload []byte

	err = database.Db.QueryRow(`
		SELECT jsonb_build_object(
			'node_id', fn.node_id::text,
			'template_id', n.template_id::text,
			'name', sct.name,
			'description', sct.description,
			'type', COALESCE(get_base_type_json(sct.type_id), '{}'::jsonb)
		)::text
		FROM public.first_nodes fn
		INNER JOIN public.nodes n
			ON n.id = fn.node_id
			AND n.ruleset_id = fn.ruleset_id
		INNER JOIN public.static_components_templates sct
			ON sct.id = n.template_id
		WHERE fn.ruleset_id = $1
		LIMIT 1
	`, ruleset_id).Scan(&payload)

	if err != nil {
		if err == sql.ErrNoRows {
			code, err = http.StatusNotFound, errors.New("no first node found for this ruleset")
			return
		}
		code, err = http.StatusInternalServerError, errors.New("database error: "+err.Error())
		return
	}
	if err = json.Unmarshal(payload, &node); err != nil {
		code = http.StatusInternalServerError
		return
	}
	return
}

// @BasePath /api/nodes
// Node godoc
// @Summary Nodes - Get first node
// @Schemes
// @Description Returns the first node of the given ruleset with resolved type
// @Tags nodes
// @Param ruleset_id path string true "id of the ruleset"
// @Produce json
// @Success 200 {object} NodeInfos
// @Router /api/:ruleset_id/first_node [get]
func ReadRulesetFirstNode(c *gin.Context) {
	rulesetID := c.Param("ruleset_id")
	if rulesetID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing ruleset_id"})
		return
	}

	node, code, err := GetFirstNode(rulesetID)
	if err != nil {
		c.AbortWithStatusJSON(code, gin.H{"error": err.Error()})
	}
	c.JSON(http.StatusOK, node)
}
