/*
** D&GINE Project, 2026
** API
** File description:
** characters/shared.go
 */

package characters

import (
	"api/src/controllers/nodes"
	"api/src/controllers/shared_types"
	"encoding/json"
)

type RowReadResponse struct {
	Id       string `json:"id"`
	PlayerId string `json:"player_id"`
	Name     string `json:"name"`
}

type Component struct {
	Name  string                 `json:"name"`
	Value json.RawMessage        `json:"value" swaggertype:"object"`
	Type  nodes.NodeTypeResponse `json:"type"`
}

type ComponentMap = map[string]Component

type EntityComponents struct {
	StaticComponents  ComponentMap `json:"static_components"`
	DynamicComponents ComponentMap `json:"dynamic_components"`
}

type Entity struct {
	Id          string           `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Components  EntityComponents `json:"components"`
}

type CharacterUpdateBody struct {
	Name        string               `json:"name"`
	Description string               `json:"description"`
	NodeValues  shared_types.NodeMap `json:"node_values"`
}
