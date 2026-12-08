package nodes

import (
	"api/src/controllers/shared_types"
	"api/src/database"
	"api/src/internal/scripting"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

const maxNextNodeDepth = 67000

func ResolveNextNode(c *gin.Context, ruleset_id string, target_node_id string, body GetNextNodeRequest) (res GetNextNodeResponse, code int, err error) {
	currentTreeMap := map[string]any{}
	if body.CurrentTree != nil {
		rawCurrentTree, err := json.Marshal(body.CurrentTree)
		if err != nil {
			return res, http.StatusInternalServerError, errors.New("Failed to encode current_tree")
		}
		if err := json.Unmarshal(rawCurrentTree, &currentTreeMap); err != nil {
			return res, http.StatusInternalServerError, errors.New("Failed to parse current_tree")
		}
	}

	targetData, err := loadNodeData(ruleset_id, target_node_id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return res, http.StatusNotFound, errors.New("Target node not found for this ruleset")
		}
		return res, http.StatusInternalServerError, errors.New("Database error: " + err.Error())
	}

	// No script on target = last node
	if !targetData.NextScriptID.Valid || targetData.NextScriptID.String == "" {
		return GetNextNodeResponse{
			Next: &NextNodeResponse{
				NodeInfos: targetData.NodeInfos,
				Final:     true,
			},
		}, http.StatusOK, nil
	}

	if !targetData.Script.Valid || targetData.Script.String == "" {
		return res, http.StatusInternalServerError, errors.New("next script id is set but script content is missing")
	}

	visited := map[string]struct{}{target_node_id: {}}
	nextChain, err := resolveNextChain(
		c,
		ruleset_id,
		targetData,
		body.NodeList,
		currentTreeMap,
		visited,
		maxNextNodeDepth,
	)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, errScriptNodeNotFound) || errors.Is(err, errCycleDetected) || errors.Is(err, errDepthExceeded) {
			status = http.StatusBadRequest
		}
		return res, status, err
	}

	return GetNextNodeResponse{Next: nextChain}, http.StatusOK, nil
}

// @BasePath /api/nodes
// Node godoc
// @Summary Nodes - Get next node
// @Schemes
// @Description Returns next node metadata for a given target node
// @Tags nodes
// @Accept json
// @Produce json
// @Param ruleset_id path string true "id of the ruleset"
// @Param target_node path string true "id of the target node"
// @Param payload body GetNextNodeRequest true "node values and current tree"
// @Success 200 {object} GetNextNodeResponse
// @Router /api/:ruleset_id/get_next_node/:target_node [post]
func GetNextNode(c *gin.Context) {
	rulesetID := c.Param("ruleset_id")
	targetNodeID := c.Param("target_node")
	if rulesetID == "" || targetNodeID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing path params"})
		return
	}

	var body GetNextNodeRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON body"})
		return
	}

	res, code, err := ResolveNextNode(c, rulesetID, targetNodeID, body)
	if err != nil {
		c.AbortWithStatusJSON(code, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

var (
	errScriptNodeNotFound = errors.New("script returned unknown next node for this ruleset")
	errCycleDetected      = errors.New("cycle detected while resolving next nodes")
	errDepthExceeded      = errors.New("max next-node depth exceeded")
)

func resolveNextChain(
	c *gin.Context,
	rulesetID string,
	current DbNodeData,
	nodeList shared_types.NodeList,
	currentTree map[string]any,
	visited map[string]struct{},
	remainingDepth int,
) (*NextNodeResponse, error) {
	if remainingDepth <= 0 {
		return nil, errDepthExceeded
	}

	rawResult, err := scripting.ScriptEngine.Eval(
		c.Request.Context(),
		current.Script.String,
		"get_next_node",
		[]any{nodeList.NodeValues, currentTree, current.NodeId, current.Params},
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("script execution error: %w", err)
	}

	nextNodeID, err := scripting.AsOptionalString(rawResult)
	if err != nil {
		return nil, fmt.Errorf("script return type error: %w", err)
	}
	if nextNodeID == nil {
		return nil, nil
	}

	if _, alreadySeen := visited[*nextNodeID]; alreadySeen {
		return nil, errCycleDetected
	}
	visited[*nextNodeID] = struct{}{}

	nextData, err := loadNodeData(rulesetID, *nextNodeID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errScriptNodeNotFound
		}
		return nil, err
	}

	response := &NextNodeResponse{
		NodeInfos: nextData.NodeInfos,
		Final:     !nextData.NextScriptID.Valid || nextData.NextScriptID.String == "",
	}

	if response.Final {
		return response, nil
	}

	if !nextData.Script.Valid || nextData.Script.String == "" {
		return nil, fmt.Errorf("next script id is set but script content is missing for node %s", nextData.NodeId)
	}

	appendNodeToTree(currentTree, nextData.NodeId)
	child, err := resolveNextChain(c, rulesetID, nextData, nodeList, currentTree, visited, remainingDepth-1)
	if err != nil {
		return nil, err
	}
	response.Next = child
	return response, nil
}

func loadNodeData(rulesetID string, nodeID string) (DbNodeData, error) {
	var out DbNodeData
	var typeRaw []byte
	var paramsRaw []byte

	err := database.Db.QueryRow(`
		SELECT
			n.id::text AS node_id,
			n.template_id::text AS template_id,
			sct.name AS name,
			sct.description AS description,
			n.next_script_id::text AS next_script_id,
			ns.script AS script,
			n.next_script_params::text AS params_json,
			COALESCE(get_base_type_json(sct.type_id), '{}'::jsonb)::text AS type_json
		FROM public.nodes n
		INNER JOIN public.static_components_templates sct
			ON sct.id = n.template_id
		LEFT JOIN public.next_scripts ns
			ON ns.id = n.next_script_id
		WHERE n.ruleset_id = $1 AND n.id = $2
		LIMIT 1
	`, rulesetID, nodeID).Scan(&out.NodeId, &out.TemplateId, &out.Name, &out.Description, &out.NextScriptID, &out.Script, &paramsRaw, &typeRaw)
	if err != nil {
		return out, err
	}

	out.Params = map[string]any{}
	if len(paramsRaw) > 0 {
		if err := json.Unmarshal(paramsRaw, &out.Params); err != nil {
			return out, fmt.Errorf("invalid next_script_params from database for node %s", nodeID)
		}
	}

	if len(typeRaw) == 0 {
		typeRaw = []byte(`{}`)
	}
	if err := json.Unmarshal(typeRaw, &out.Type); err != nil {
		return out, fmt.Errorf("invalid type payload from database for node %s", nodeID)
	}
	return out, nil
}

func appendNodeToTree(tree map[string]any, nodeID string) {
	if tree == nil {
		return
	}
	if len(tree) == 0 {
		tree["node_id"] = nodeID
		return
	}

	current := tree
	for {
		if id, ok := current["node_id"].(string); ok && id == nodeID {
			return
		}

		nextAny, hasNext := current["next"]
		if !hasNext || nextAny == nil {
			current["next"] = map[string]any{"node_id": nodeID}
			return
		}

		nextMap, ok := nextAny.(map[string]any)
		if !ok {
			current["next"] = map[string]any{"node_id": nodeID}
			return
		}
		current = nextMap
	}
}
