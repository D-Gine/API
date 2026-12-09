package characters

import (
	"api/src/controllers/components"
	"api/src/controllers/nodes"
	"api/src/controllers/shared_types"
	"net/http"

	"github.com/gin-gonic/gin"
)

func appendToCurrentTree(root **nodes.CurrentTree, nodeID string) {
	if *root == nil {
		*root = &nodes.CurrentTree{NodeId: nodeID}
		return
	}
	curr := *root
	for curr.Next != nil {
		curr = curr.Next
	}
	curr.Next = &nodes.CurrentTree{NodeId: nodeID}
}

func generateAndStoreNode(
	c *gin.Context,
	nodeID string,
	templateID string,
	generatedComponents shared_types.ComponentMap,
	nodeValues shared_types.NodeMap,
) (int, error) {
	generated, code, err := components.GenerateComponentsByIds(c, []string{templateID}, generatedComponents)
	if err != nil {
		return code, err
	}
	if val, ok := generated[templateID]; ok {
		generatedComponents[templateID] = val
		nodeValues[nodeID] = val
	}
	return http.StatusOK, nil
}

// @BasePath /api/:ruleset_id/character/generate
// Character godoc
// @Summary Characters - Generate character
// @Schemes
// @Description Generates a full character by traversing the ruleset node graph from the first node
// @Tags characters
// @Produce json
// @Param ruleset_id path string true "id of the ruleset"
// @Success 200 {object} nodes.GetNextNodeRequest
// @Router /api/:ruleset_id/character/generate [get]
func GenerateCharacter(c *gin.Context) {
	rulesetID := c.Param("ruleset_id")
	if rulesetID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing ruleset_id"})
		return
	}

	firstNode, code, err := nodes.GetFirstNode(rulesetID)
	if err != nil {
		c.AbortWithStatusJSON(code, gin.H{"error": err.Error()})
		return
	}

	generatedComponents := make(shared_types.ComponentMap)
	nodeValues := make(shared_types.NodeMap)
	var currentTree *nodes.CurrentTree

	if code, err := generateAndStoreNode(c, firstNode.NodeId, firstNode.TemplateId, generatedComponents, nodeValues); err != nil {
		c.AbortWithStatusJSON(code, gin.H{"error": err.Error()})
		return
	}
	appendToCurrentTree(&currentTree, firstNode.NodeId)

	lastNodeID := firstNode.NodeId
	for {
		res, code, err := nodes.ResolveNextNode(c, rulesetID, lastNodeID, nodes.GetNextNodeRequest{
			NodeList: shared_types.NodeList{
				NodeValues: nodeValues,
			},
			CurrentTree: currentTree,
		})
		if err != nil {
			c.AbortWithStatusJSON(code, gin.H{"error": err.Error()})
			return
		}
		if res.Next == nil {
			break
		}

		var lastNode *nodes.NextNodeResponse
		for curr := res.Next; curr != nil; curr = curr.Next {
			if curr.NodeId != lastNodeID {
				if code, err := generateAndStoreNode(c, curr.NodeId, curr.TemplateId, generatedComponents, nodeValues); err != nil {
					c.AbortWithStatusJSON(code, gin.H{"error": err.Error()})
					return
				}
				appendToCurrentTree(&currentTree, curr.NodeId)
			}
			lastNode = curr
		}

		if lastNode == nil || lastNode.Final {
			break
		}
		lastNodeID = lastNode.NodeId
	}

	c.JSON(http.StatusOK, gin.H{
		"node_list":    nodeValues,
		"current_tree": currentTree,
	})
}
