package types

import (
	"api/src/controllers/shared_types"
	typegeneration "api/src/controllers/type_generation"
	"net/http"

	"github.com/gin-gonic/gin"
)

// @BasePath /api/:ruleset_id/type/:id/generate
// Nodes godoc
// @Summary Types - generate one type
// @Schemes
// @Description generate a type value with component map
// @Tags types
// @Accept json
// @Produce json
// @Param creds body shared_types.ComponentMap true "ruleset related informations that will be later needed for the login process"
// @Success 200 {object} map[string]object "generated components"
// @Router /api/:ruleset_id/type/:id/generate [post]
func GenerateType(ctx *gin.Context) {
	// ruleset_id := ctx.Param("ruleset_id")
	id := ctx.Param("id")

	var body shared_types.ComponentMap
	if err := ctx.ShouldBindBodyWithJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: Invalid body"})
		return
	}
	generated, code, err := typegeneration.GenerateTypesByIds(ctx, []string{id}, body)

	if err != nil {
		ctx.JSON(code, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(code, generated)
}

// @BasePath /api/:ruleset_id/type/generate
// Nodes godoc
// @Summary Types - generate multiple type
// @Schemes
// @Description generate multiple type values with component map
// @Tags types
// @Accept json
// @Produce json
// @Param creds body shared_types.GenerationMultipleBody true "ruleset related informations that will be later needed for the login process"
// @Success 200 {object} map[string]object "generated components"
// @Router /api/:ruleset_id/type/generate [post]
func GenerateTypes(ctx *gin.Context) {
	// ruleset_id := ctx.Param("ruleset_id")
	var body shared_types.GenerationMultipleBody
	if err := ctx.ShouldBindBodyWithJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: Invalid body"})
		return
	}
	generated, code, err := typegeneration.GenerateTypesByIds(ctx, body.Ids, body.Components)

	if err != nil {
		ctx.JSON(code, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(code, generated)
}
